package imageusecase

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/converter"
	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/internal/outbound/repository"
	"github.com/Hidayathamir/karcisdotcom/pkg/constant/bucketname"
	"github.com/Hidayathamir/karcisdotcom/pkg/constant/column"
	"github.com/Hidayathamir/karcisdotcom/pkg/constant/s3key"
	"github.com/Hidayathamir/karcisdotcom/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/karcisdotcom/pkg/errkit"
	"github.com/Hidayathamir/karcisdotcom/pkg/logkit"
	"github.com/Hidayathamir/karcisdotcom/pkg/mention"
	"github.com/Hidayathamir/karcisdotcom/pkg/validatorkit"
	"gorm.io/gorm"
)

func (u *ImageUsecaseImpl) BatchUpdateImageCommentCount(ctx context.Context, req dto.BatchUpdateImageCommentCountRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).BatchUpdateImageCommentCount")
	}

	for _, v := range req.ImageIncreaseCommentCountList {
		err = u.ImageRepository.IncrementCommentCountByID(ctx, u.DB, v.ImageID, v.Count)
		if err != nil {
			logkit.Logger.WithContext(ctx).WithError(err).WithField("v", v).Warn()
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).BatchUpdateImageCommentCount")
		}
	}

	return nil
}

func (u *ImageUsecaseImpl) BatchUpdateImageLikeCount(ctx context.Context, req dto.BatchUpdateImageLikeCountRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).BatchUpdateImageLikeCount")
	}

	for _, v := range req.ImageIncreaseLikeCountList {
		err = u.reconcileLikeCount(ctx, v.ImageID)
		if err != nil {
			logkit.Logger.WithContext(ctx).WithError(err).WithField("v", v).Warn()
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).BatchUpdateImageLikeCount")
		}
	}

	return nil
}

// reconcileLikeCount sets images.like_count to the number of active like rows
// instead of applying the event's delta verbatim: a duplicated, replayed or
// lost event then cannot drift the counter away from the likes table.
func (u *ImageUsecaseImpl) reconcileLikeCount(ctx context.Context, imageID int64) error {
	image := entity.Image{}
	err := u.ImageRepository.FindByID(ctx, u.DB, &image, imageID)
	if err != nil {
		if errkit.GetHTTPError(err).HTTPCode == http.StatusNotFound {
			logkit.Logger.WithContext(ctx).WithField("image_id", imageID).Warn("image not found, skip like count reconcile")
			return nil
		}
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).reconcileLikeCount")
	}

	likeList := entity.LikeList{}
	// A negative limit means no limit; the row count itself is the truth we want.
	err = u.LikeRepository.FindByImageID(ctx, u.DB, &likeList, imageID, time.Time{}, 0, -1)
	if err != nil {
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).reconcileLikeCount")
	}

	delta := len(likeList) - image.LikeCount
	if delta == 0 {
		return nil
	}

	err = u.ImageRepository.IncrementLikeCountByID(ctx, u.DB, imageID, delta)
	if err != nil {
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).reconcileLikeCount")
	}

	return nil
}

func (u *ImageUsecaseImpl) CleanupDeletedImageStorage(ctx context.Context, req dto.CleanupDeletedImageStorageRequest) error {
	s3DeleteReq := dto.S3DeleteObjectRequest{
		Bucket: bucketname.Image,
		Key:    s3key.KeyFromImageURL(u.Cfg.GetAWSBaseEndpoint(), req.URL),
	}

	_, err := u.S3Client.DeleteObject(ctx, s3DeleteReq)
	if err != nil {
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).CleanupDeletedImageStorage")
	}

	return nil
}

func (u *ImageUsecaseImpl) Comment(ctx context.Context, req dto.CommentImageRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).Comment")
	}

	comment := entity.Comment{}
	converter.DtoCommentImageRequestToEntityComment(ctx, req, &comment)

	event := dto.ImageCommentedEvent{}
	converter.EntityCommentToDtoImageCommentedEvent(comment, &event)

	err = u.DB.Transaction(func(tx *gorm.DB) error {
		if req.ParentCommentID != nil {
			err := u.validateParentComment(ctx, tx, req.ImageID, *req.ParentCommentID)
			if err != nil {
				return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).Comment")
			}
		}

		err := u.CommentRepository.Create(ctx, tx, &comment)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).Comment")
		}

		err = u.ImageProducer.SendImageCommented(ctx, tx, &event)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).Comment")
		}

		err = u.sendMentionSync(ctx, tx, entity.NotificationSourceComment, comment.ID)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).Comment")
		}

		return nil
	})
	if err != nil {
		return err
	}

	return nil
}

// validateParentComment enforces Instagram-style one-level replies: the parent
// must exist, belong to the same image, and itself be top-level.
func (u *ImageUsecaseImpl) validateParentComment(ctx context.Context, tx *gorm.DB, imageID int64, parentCommentID int64) error {
	parent := entity.Comment{}
	err := u.CommentRepository.FindByID(ctx, tx, &parent, parentCommentID)
	if err != nil {
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).validateParentComment")
	}

	if parent.ImageID != imageID {
		err := errors.New("parent comment does not belong to this image")
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).validateParentComment")
	}

	if parent.ParentCommentID != nil {
		err := errors.New("replies to replies are not allowed")
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).validateParentComment")
	}

	return nil
}

func (u *ImageUsecaseImpl) LikeComment(ctx context.Context, req dto.LikeCommentRequest) (dto.CommentLikeResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.CommentLikeResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).LikeComment")
	}

	userAuth := ctxuserauth.Get(ctx)

	err = u.DB.Transaction(func(tx *gorm.DB) error {
		comment, err := u.findCommentForImage(ctx, tx, req.ImageID, req.CommentID)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).LikeComment")
		}

		err = u.CommentLikeRepository.Create(ctx, tx, &entity.CommentLike{
			UserID:    userAuth.ID,
			CommentID: comment.ID,
		})
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).LikeComment")
		}

		return nil
	})
	if err != nil {
		return dto.CommentLikeResponse{}, err
	}

	likeCount, err := u.commentLikeCount(ctx, u.DB, req.CommentID)
	if err != nil {
		return dto.CommentLikeResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).LikeComment")
	}

	// Liking is idempotent, so after this call the current user has liked it.
	return dto.CommentLikeResponse{LikeCount: likeCount, Liked: true}, nil
}

func (u *ImageUsecaseImpl) UnlikeComment(ctx context.Context, req dto.UnlikeCommentRequest) (dto.CommentLikeResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.CommentLikeResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).UnlikeComment")
	}

	userAuth := ctxuserauth.Get(ctx)

	err = u.DB.Transaction(func(tx *gorm.DB) error {
		_, err := u.findCommentForImage(ctx, tx, req.ImageID, req.CommentID)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).UnlikeComment")
		}

		// Unliking something not liked is a no-op; RowsAffected 0 is fine.
		_, err = u.CommentLikeRepository.DeleteByUserIDAndCommentID(ctx, tx, userAuth.ID, req.CommentID)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).UnlikeComment")
		}

		return nil
	})
	if err != nil {
		return dto.CommentLikeResponse{}, err
	}

	likeCount, err := u.commentLikeCount(ctx, u.DB, req.CommentID)
	if err != nil {
		return dto.CommentLikeResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).UnlikeComment")
	}

	return dto.CommentLikeResponse{LikeCount: likeCount, Liked: false}, nil
}

// findCommentForImage enforces that the comment exists, isn't deleted, and
// belongs to the image. FindByID filters soft-deleted comments (gorm.DeletedAt).
func (u *ImageUsecaseImpl) findCommentForImage(ctx context.Context, db *gorm.DB, imageID int64, commentID int64) (entity.Comment, error) {
	comment := entity.Comment{}
	err := u.CommentRepository.FindByID(ctx, db, &comment, commentID)
	if err != nil {
		return entity.Comment{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).findCommentForImage")
	}

	if comment.ImageID != imageID {
		err := errors.New("comment does not belong to this image")
		err = errkit.SetCode(err, http.StatusNotFound)
		return entity.Comment{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).findCommentForImage")
	}

	return comment, nil
}

func (u *ImageUsecaseImpl) commentLikeCount(ctx context.Context, db *gorm.DB, commentID int64) (int, error) {
	counts, err := u.CommentLikeRepository.CountByCommentIDs(ctx, db, []int64{commentID})
	if err != nil {
		return 0, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).commentLikeCount")
	}
	return int(counts[commentID]), nil
}

func (u *ImageUsecaseImpl) DeleteImage(ctx context.Context, req dto.DeleteImageRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).DeleteImage")
	}

	userAuth := ctxuserauth.Get(ctx)

	image := entity.Image{}
	err = u.ImageRepository.FindByID(ctx, u.DB, &image, req.ID)
	if err != nil {
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).DeleteImage")
	}

	if image.UserID != userAuth.ID {
		err := errors.New("only the owner may delete this image")
		err = errkit.SetCode(err, http.StatusForbidden)
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).DeleteImage")
	}

	// De-index first: a search failure rolls the delete back, so the API never
	// reports success while the image is still served by Explore. The reverse
	// order (row gone, document left behind) would be silent exposure. The S3
	// object is cleaned up asynchronously via the outbox, so a storage failure
	// never blocks the delete.
	err = u.DB.Transaction(func(tx *gorm.DB) error {
		err := u.ImageSearch.DeleteImage(ctx, image.ID)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).DeleteImage")
		}

		err = u.ImageRepository.DeleteByID(ctx, tx, &image)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).DeleteImage")
		}

		err = u.ImageTagRepository.DeleteByImageID(ctx, tx, image.ID)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).DeleteImage")
		}

		removeReq := dto.RemoveImageHashtagsRequest{ImageID: image.ID}
		err = u.HashtagUsecase.RemoveImageHashtags(ctx, tx, removeReq)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).DeleteImage")
		}

		event := dto.ImageDeletedEvent{}
		converter.EntityImageToDtoImageDeletedEvent(image, &event)

		err = u.ImageProducer.SendImageDeleted(ctx, tx, &event)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).DeleteImage")
		}

		err = u.sendMentionSync(ctx, tx, entity.NotificationSourceImage, image.ID)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).DeleteImage")
		}

		return nil
	})
	if err != nil {
		return err
	}

	err = u.syncTagNotifications(ctx, image.ID, userAuth.ID, nil)
	if err != nil {
		return err
	}

	return nil
}

func (u *ImageUsecaseImpl) DeleteImageComment(ctx context.Context, req dto.DeleteImageCommentRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).DeleteImageComment")
	}

	userAuth := ctxuserauth.Get(ctx)

	comment := entity.Comment{}
	err = u.CommentRepository.FindByID(ctx, u.DB, &comment, req.CommentID)
	if err != nil {
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).DeleteImageComment")
	}

	if comment.ImageID != req.ImageID {
		err := errors.New("comment does not belong to this image")
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).DeleteImageComment")
	}

	image := entity.Image{}
	err = u.ImageRepository.FindByID(ctx, u.DB, &image, req.ImageID)
	if err != nil {
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).DeleteImageComment")
	}

	if comment.UserID != userAuth.ID && image.UserID != userAuth.ID {
		err := errors.New("only the comment owner or image owner may delete this comment")
		err = errkit.SetCode(err, http.StatusForbidden)
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).DeleteImageComment")
	}

	event := dto.ImageCommentedEvent{
		UserID:  userAuth.ID,
		ImageID: req.ImageID,
		Count:   -1, // decrement the image's comment count downstream
	}

	err = u.DB.Transaction(func(tx *gorm.DB) error {
		var replyIDs []int64
		if comment.ParentCommentID == nil {
			replies := entity.CommentList{}
			err := u.CommentRepository.FindRepliesByParentIDs(ctx, tx, &replies, []int64{comment.ID})
			if err != nil {
				return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).DeleteImageComment")
			}
			for i := range replies {
				replyIDs = append(replyIDs, replies[i].ID)
			}
		}

		err := u.CommentRepository.DeleteByID(ctx, tx, &comment)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).DeleteImageComment")
		}

		// Replies are returnable only through their parent, so deleting a
		// top-level comment must remove them too or they become unreachable.
		if comment.ParentCommentID == nil {
			affected, err := u.CommentRepository.DeleteRepliesByParentID(ctx, tx, comment.ID)
			if err != nil {
				return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).DeleteImageComment")
			}
			event.Count -= int(affected)
		}

		err = u.ImageProducer.SendImageCommented(ctx, tx, &event)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).DeleteImageComment")
		}

		err = u.sendMentionSync(ctx, tx, entity.NotificationSourceComment, comment.ID)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).DeleteImageComment")
		}
		for _, replyID := range replyIDs {
			err = u.sendMentionSync(ctx, tx, entity.NotificationSourceComment, replyID)
			if err != nil {
				return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).DeleteImageComment")
			}
		}

		return nil
	})
	if err != nil {
		return err
	}

	return nil
}

func (u *ImageUsecaseImpl) Explore(ctx context.Context, req dto.ExploreRequest) (dto.ExploreResponse, error) {
	cursor, hasCursor, err := req.Page.DecodeCursor()
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ExploreResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).Explore")
	}

	var cursorCreatedAt time.Time
	var cursorID int64
	if hasCursor {
		cursorCreatedAt = cursor.CreatedAt
		cursorID = cursor.ID
	}

	limit := req.Page.NormalizedLimit()

	// Elasticsearch is the source of truth here; fetch one extra hit to know
	// whether a further page exists.
	imageList := entity.ImageList{}
	err = u.ImageSearch.SearchImages(ctx, &imageList, cursorCreatedAt, cursorID, limit+1)
	if err != nil {
		return dto.ExploreResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).Explore")
	}

	imageList = liveImages(imageList)

	hasMore := len(imageList) > limit
	if hasMore {
		imageList = imageList[:limit]
	}

	res := dto.ImageResponseList{}
	converter.EntityImageListToDtoImageResponseList(imageList, &res)

	var lastCreatedAt time.Time
	var lastID int64
	if len(imageList) > 0 {
		last := imageList[len(imageList)-1]
		lastCreatedAt = last.CreatedAt
		lastID = last.ID
	}

	return dto.PageFrom(res, hasMore, lastCreatedAt, lastID), nil
}

// liveImages drops documents whose image row is already soft-deleted. The index is
// the read model for Explore and SearchImages, so a document can outlive its row
// when a de-index failed or a re-index raced the delete; the flag carried in the
// document is therefore checked on the way out too.
func liveImages(imageList entity.ImageList) entity.ImageList {
	live := imageList[:0]
	for _, image := range imageList {
		if image.DeletedAt.Valid {
			continue
		}
		live = append(live, image)
	}
	return live
}

// enrichCommentLikes fills like_count + liked for every top-level comment and
// reply in res, for currentUser (nil means no liked flag can match).
func (u *ImageUsecaseImpl) enrichCommentLikes(ctx context.Context, db *gorm.DB, currentUser *dto.UserAuth, res *dto.CommentResponseList) error {
	commentIDs := []int64{}
	for _, comment := range *res {
		commentIDs = append(commentIDs, comment.ID)
		for _, reply := range comment.Replies {
			commentIDs = append(commentIDs, reply.ID)
		}
	}
	if len(commentIDs) == 0 {
		return nil
	}

	// No like repository wired (e.g. unit tests): comments carry no like data.
	if u.CommentLikeRepository == nil {
		return nil
	}

	counts, err := u.CommentLikeRepository.CountByCommentIDs(ctx, db, commentIDs)
	if err != nil {
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).enrichCommentLikes")
	}

	liked := map[int64]struct{}{}
	if currentUser != nil {
		liked, err = u.CommentLikeRepository.FindLikedCommentIDs(ctx, db, currentUser.ID, commentIDs)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).enrichCommentLikes")
		}
	}

	for i := range *res {
		id := (*res)[i].ID
		(*res)[i].LikeCount = int(counts[id])
		_, (*res)[i].Liked = liked[id]
		for j := range (*res)[i].Replies {
			replyID := (*res)[i].Replies[j].ID
			(*res)[i].Replies[j].LikeCount = int(counts[replyID])
			_, (*res)[i].Replies[j].Liked = liked[replyID]
		}
	}

	return nil
}

func (u *ImageUsecaseImpl) GetComment(ctx context.Context, req dto.GetCommentRequest) (dto.CommentsResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.CommentsResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).GetComment")
	}

	cursor, hasCursor, err := req.Page.DecodeCursor()
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.CommentsResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).GetComment")
	}

	var cursorCreatedAt time.Time
	var cursorID int64
	if hasCursor {
		cursorCreatedAt = cursor.CreatedAt
		cursorID = cursor.ID
	}

	limit := req.Page.NormalizedLimit()

	// fetch one extra row to know whether a further page exists.
	commentList := entity.CommentList{}
	err = u.CommentRepository.FindTopLevelByImageID(ctx, u.DB, &commentList, req.ImageID, cursorCreatedAt, cursorID, limit+1)
	if err != nil {
		return dto.CommentsResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).GetComment")
	}

	hasMore := len(commentList) > limit
	if hasMore {
		commentList = commentList[:limit]
	}

	res := dto.CommentResponseList{}
	converter.EntityCommentListToDtoCommentResponseList(commentList, &res)

	if len(commentList) > 0 {
		parentIDs := make([]int64, 0, len(commentList))
		indexByParentID := make(map[int64]int, len(commentList))
		for i, comment := range commentList {
			parentIDs = append(parentIDs, comment.ID)
			indexByParentID[comment.ID] = i
		}

		replyList := entity.CommentList{}
		err = u.CommentRepository.FindRepliesByParentIDs(ctx, u.DB, &replyList, parentIDs)
		if err != nil {
			return dto.CommentsResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).GetComment")
		}

		for _, reply := range replyList {
			if reply.ParentCommentID == nil {
				continue
			}
			i, ok := indexByParentID[*reply.ParentCommentID]
			if !ok {
				continue
			}
			r := dto.CommentReplyResponse{}
			converter.EntityCommentToDtoCommentReplyResponse(reply, &r)
			res[i].Replies = append(res[i].Replies, r)
		}
	}

	err = u.enrichCommentLikes(ctx, u.DB, ctxuserauth.Get(ctx), &res)
	if err != nil {
		return dto.CommentsResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).GetComment")
	}

	var lastCreatedAt time.Time
	var lastID int64
	if len(commentList) > 0 {
		last := commentList[len(commentList)-1]
		lastCreatedAt = last.CreatedAt
		lastID = last.ID
	}

	return dto.PageFrom(res, hasMore, lastCreatedAt, lastID), nil
}

func (u *ImageUsecaseImpl) GetFeed(ctx context.Context, req dto.FeedRequest) (dto.FeedResponse, error) {
	userAuth := ctxuserauth.Get(ctx)

	cursor, hasCursor, err := req.Page.DecodeCursor()
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.FeedResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).GetFeed")
	}

	var cursorCreatedAt time.Time
	var cursorID int64
	if hasCursor {
		cursorCreatedAt = cursor.CreatedAt
		cursorID = cursor.ID
	}

	limit := req.Page.NormalizedLimit()

	// fetch one extra row to know whether a further page exists.
	activityList := entity.ImageActivityList{}
	err = u.RepostRepository.FindImagesByFollowerID(ctx, u.DB, &activityList, userAuth.ID, cursorCreatedAt, cursorID, limit+1)
	if err != nil {
		return dto.FeedResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).GetFeed")
	}

	hasMore := len(activityList) > limit
	if hasMore {
		activityList = activityList[:limit]
	}

	usersByID, err := u.findRepostedByUsers(ctx, activityList)
	if err != nil {
		return dto.FeedResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).GetFeed")
	}

	res := dto.ImageResponseList{}
	converter.EntityImageActivityListToDtoImageResponseList(activityList, usersByID, &res)

	var lastCreatedAt time.Time
	var lastID int64
	if len(activityList) > 0 {
		last := activityList[len(activityList)-1]
		lastCreatedAt = last.ActivityCreatedAt
		lastID = last.ActivityID
	}

	return dto.PageFrom(res, hasMore, lastCreatedAt, lastID), nil
}

func (u *ImageUsecaseImpl) GetImage(ctx context.Context, req dto.GetImageRequest) (dto.ImageResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ImageResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).GetImage")
	}

	image := entity.Image{}
	err = u.ImageRepository.FindByID(ctx, u.DB, &image, req.ID)
	if err != nil {
		return dto.ImageResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).GetImage")
	}

	res := dto.ImageResponse{}
	converter.EntityImageToDtoImageResponse(image, &res)

	res.TaggedUsers, err = u.findTaggedUsers(ctx, image.ID)
	if err != nil {
		return dto.ImageResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).GetImage")
	}

	return res, nil
}

func (u *ImageUsecaseImpl) GetLike(ctx context.Context, req dto.GetLikeRequest) (dto.LikesResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.LikesResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).GetLike")
	}

	cursor, hasCursor, err := req.Page.DecodeCursor()
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.LikesResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).GetLike")
	}

	var cursorCreatedAt time.Time
	var cursorID int64
	if hasCursor {
		cursorCreatedAt = cursor.CreatedAt
		cursorID = cursor.ID
	}

	limit := req.Page.NormalizedLimit()

	// fetch one extra row to know whether a further page exists.
	likeList := entity.LikeList{}
	err = u.LikeRepository.FindByImageID(ctx, u.DB, &likeList, req.ImageID, cursorCreatedAt, cursorID, limit+1)
	if err != nil {
		return dto.LikesResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).GetLike")
	}

	hasMore := len(likeList) > limit
	if hasMore {
		likeList = likeList[:limit]
	}

	res := dto.LikeResponseList{}
	converter.EntityLikeListToDtoLikeResponseList(likeList, &res)

	var lastCreatedAt time.Time
	var lastID int64
	if len(likeList) > 0 {
		last := likeList[len(likeList)-1]
		lastCreatedAt = last.CreatedAt
		lastID = last.ID
	}

	return dto.PageFrom(res, hasMore, lastCreatedAt, lastID), nil
}

func (u *ImageUsecaseImpl) GetUserImages(ctx context.Context, req dto.UserImagesRequest) (dto.UserImagesResponse, error) {
	cursor, hasCursor, err := req.Page.DecodeCursor()
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.UserImagesResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).GetUserImages")
	}

	var cursorCreatedAt time.Time
	var cursorID int64
	if hasCursor {
		cursorCreatedAt = cursor.CreatedAt
		cursorID = cursor.ID
	}

	limit := req.Page.NormalizedLimit()

	// fetch one extra row to know whether a further page exists.
	activityList := entity.ImageActivityList{}
	err = u.RepostRepository.FindImagesByUserID(ctx, u.DB, &activityList, req.UserID, cursorCreatedAt, cursorID, limit+1)
	if err != nil {
		return dto.UserImagesResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).GetUserImages")
	}

	hasMore := len(activityList) > limit
	if hasMore {
		activityList = activityList[:limit]
	}

	usersByID, err := u.findRepostedByUsers(ctx, activityList)
	if err != nil {
		return dto.UserImagesResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).GetUserImages")
	}

	res := dto.ImageResponseList{}
	converter.EntityImageActivityListToDtoImageResponseList(activityList, usersByID, &res)

	var lastCreatedAt time.Time
	var lastID int64
	if len(activityList) > 0 {
		last := activityList[len(activityList)-1]
		lastCreatedAt = last.ActivityCreatedAt
		lastID = last.ActivityID
	}

	return dto.PageFrom(res, hasMore, lastCreatedAt, lastID), nil
}

// replaceImageTags rewrites the image's tag rows, dropping ids that do not
// belong to an existing user. It returns the user ids that were actually
// stored so the caller can sync tag notifications to the same set.
func (u *ImageUsecaseImpl) replaceImageTags(ctx context.Context, db *gorm.DB, imageID int64, tags dto.ImageTagInputList) ([]int64, error) {
	if len(tags) == 0 {
		err := u.ImageTagRepository.ReplaceImageTags(ctx, db, imageID, nil)
		if err != nil {
			return nil, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).replaceImageTags")
		}
		return nil, nil
	}

	userIDs := make([]int64, 0, len(tags))
	for _, tag := range tags {
		userIDs = append(userIDs, tag.UserID)
	}

	users := entity.UserList{}
	err := u.UserRepository.FindByIDs(ctx, db, &users, userIDs)
	if err != nil {
		return nil, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).replaceImageTags")
	}
	existing := make(map[int64]struct{}, len(users))
	for i := range users {
		existing[users[i].ID] = struct{}{}
	}

	tagList := make(entity.ImageTagList, 0, len(tags))
	storedUserIDs := make([]int64, 0, len(tags))
	for _, tag := range tags {
		if _, ok := existing[tag.UserID]; !ok {
			continue
		}
		tagList = append(tagList, entity.ImageTag{
			ImageID:      imageID,
			TaggedUserID: tag.UserID,
			X:            tag.X,
			Y:            tag.Y,
		})
		storedUserIDs = append(storedUserIDs, tag.UserID)
	}

	err = u.ImageTagRepository.ReplaceImageTags(ctx, db, imageID, tagList)
	if err != nil {
		return nil, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).replaceImageTags")
	}

	return storedUserIDs, nil
}

// imageTagsFromRequest merges the two accepted input shapes. The richer "tags"
// form wins when the same user appears in both.
func imageTagsFromRequest(taggedUserIDs []int64, tags dto.ImageTagInputList) dto.ImageTagInputList {
	merged := make(dto.ImageTagInputList, 0, len(taggedUserIDs)+len(tags))
	seen := make(map[int64]struct{}, len(taggedUserIDs)+len(tags))

	appendTag := func(tag dto.ImageTagInput) {
		if tag.UserID <= 0 {
			return
		}
		if _, ok := seen[tag.UserID]; ok {
			return
		}
		seen[tag.UserID] = struct{}{}
		merged = append(merged, tag)
	}

	for _, tag := range tags {
		appendTag(tag)
	}
	for _, userID := range taggedUserIDs {
		appendTag(dto.ImageTagInput{UserID: userID})
	}

	return merged
}

func (u *ImageUsecaseImpl) syncTagNotifications(ctx context.Context, imageID int64, actorID int64, userIDs []int64) error {
	req := dto.SyncNotificationTagsRequest{
		ImageID: imageID,
		ActorID: actorID,
		UserIDs: userIDs,
	}
	err := u.NotifUsecase.SyncTags(ctx, req)
	if err != nil {
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).syncTagNotifications")
	}
	return nil
}

func (u *ImageUsecaseImpl) findTaggedUsers(ctx context.Context, imageID int64) (dto.TaggedUserResponseList, error) {
	res := dto.TaggedUserResponseList{}

	tagList := entity.ImageTagList{}
	err := u.ImageTagRepository.FindByImageID(ctx, u.DB, &tagList, imageID)
	if err != nil {
		return res, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).findTaggedUsers")
	}
	if len(tagList) == 0 {
		return res, nil
	}

	userIDs := make([]int64, 0, len(tagList))
	for i := range tagList {
		userIDs = append(userIDs, tagList[i].TaggedUserID)
	}

	users := entity.UserList{}
	err = u.UserRepository.FindByIDs(ctx, u.DB, &users, userIDs)
	if err != nil {
		return res, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).findTaggedUsers")
	}

	converter.EntityImageTagListAndUserListToDtoTaggedUserResponseList(tagList, users, &res)

	return res, nil
}

func (u *ImageUsecaseImpl) GetTaggedImages(ctx context.Context, req dto.TaggedImagesRequest) (dto.TaggedImagesResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.TaggedImagesResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).GetTaggedImages")
	}

	cursor, hasCursor, err := req.Page.DecodeCursor()
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.TaggedImagesResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).GetTaggedImages")
	}

	var cursorCreatedAt time.Time
	var cursorID int64
	if hasCursor {
		cursorCreatedAt = cursor.CreatedAt
		cursorID = cursor.ID
	}

	// Only an existing user has tagged photos; an unknown id is a 404, not an
	// empty page.
	user := entity.User{}
	err = u.UserRepository.FindByID(ctx, u.DB, &user, req.UserID)
	if err != nil {
		return dto.TaggedImagesResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).GetTaggedImages")
	}

	limit := req.Page.NormalizedLimit()

	imageList := entity.ImageList{}
	err = u.ImageTagRepository.FindImagesByTaggedUserID(ctx, u.DB, &imageList, req.UserID, cursorCreatedAt, cursorID, limit+1)
	if err != nil {
		return dto.TaggedImagesResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).GetTaggedImages")
	}

	hasMore := len(imageList) > limit
	if hasMore {
		imageList = imageList[:limit]
	}

	res := dto.ImageResponseList{}
	converter.EntityImageListToDtoImageResponseList(imageList, &res)

	var lastCreatedAt time.Time
	var lastID int64
	if len(imageList) > 0 {
		last := imageList[len(imageList)-1]
		lastCreatedAt = last.CreatedAt
		lastID = last.ID
	}

	return dto.PageFrom(res, hasMore, lastCreatedAt, lastID), nil
}

func (u *ImageUsecaseImpl) Like(ctx context.Context, req dto.LikeImageRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).Like")
	}

	like := entity.Like{}
	converter.DtoLikeImageRequestToEntityLike(ctx, req, &like)

	event := dto.ImageLikedEvent{}
	converter.EntityLikeToDtoImageLikedEvent(like, &event)

	err = u.DB.Transaction(func(tx *gorm.DB) error {
		err := u.LikeRepository.Create(ctx, tx, &like)
		if errors.Is(err, repository.ErrAlreadyExists) {
			// Already liked: nothing was inserted, so publishing the counter
			// event would inflate like_count a second time for one edge.
			return nil
		}
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).Like")
		}

		err = u.ImageProducer.SendImageLiked(ctx, tx, &event)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).Like")
		}

		return nil
	})
	if err != nil {
		return err
	}

	return nil
}

func (u *ImageUsecaseImpl) NotifyFollowerOnUpload(ctx context.Context, req dto.NotifyFollowerOnUploadRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).NotifyFollowerOnUpload")
	}
	followList := entity.FollowList{}
	err = u.FollowRepository.FindByFollowingID(ctx, u.DB, &followList, req.UserID)
	if err != nil {
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).NotifyFollowerOnUpload")
	}
	for i := range followList {
		notifReq := dto.NotifyRequest{
			UserID:  followList[i].FollowerID,
			ActorID: req.UserID,
			Type:    entity.NotificationTypeNewPost,
		}
		err = u.NotifUsecase.Notify(ctx, notifReq)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).NotifyFollowerOnUpload")
		}
	}
	return nil
}

func (u *ImageUsecaseImpl) NotifyUserImageCommented(ctx context.Context, req dto.NotifyUserImageCommentedRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).NotifyUserImageCommented")
	}
	image := entity.Image{}
	err = u.ImageRepository.FindByID(ctx, u.DB, &image, req.ImageID)
	if err != nil {
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).NotifyUserImageCommented")
	}
	notifReq := dto.NotifyRequest{
		UserID:  image.UserID,
		ActorID: req.CommenterUserID,
		Type:    entity.NotificationTypeComment,
		ImageID: req.ImageID,
	}
	err = u.NotifUsecase.Notify(ctx, notifReq)
	if err != nil {
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).NotifyUserImageCommented")
	}
	return nil
}

func (u *ImageUsecaseImpl) NotifyUserImageLiked(ctx context.Context, req dto.NotifyUserImageLikedRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).NotifyUserImageLiked")
	}
	image := entity.Image{}
	err = u.ImageRepository.FindByID(ctx, u.DB, &image, req.ImageID)
	if err != nil {
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).NotifyUserImageLiked")
	}
	notifReq := dto.NotifyRequest{
		UserID:  image.UserID,
		ActorID: req.LikerUserID,
		Type:    entity.NotificationTypeLike,
		ImageID: req.ImageID,
	}
	err = u.NotifUsecase.Notify(ctx, notifReq)
	if err != nil {
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).NotifyUserImageLiked")
	}
	return nil
}

// findRepostedByUsers loads the users behind the repost rows so reposted_by can
// be filled in. Own posts (no repost) contribute no ids and skip the query.
func (u *ImageUsecaseImpl) findRepostedByUsers(ctx context.Context, activityList entity.ImageActivityList) (map[int64]entity.User, error) {
	userIDs := []int64{}
	seen := map[int64]bool{}
	for _, activity := range activityList {
		if activity.RepostID == 0 || seen[activity.RepostedByUserID] {
			continue
		}
		seen[activity.RepostedByUserID] = true
		userIDs = append(userIDs, activity.RepostedByUserID)
	}

	usersByID := make(map[int64]entity.User, len(userIDs))
	if len(userIDs) == 0 {
		return usersByID, nil
	}

	userList := entity.UserList{}
	err := u.UserRepository.FindByIDs(ctx, u.DB, &userList, userIDs)
	if err != nil {
		return nil, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).findRepostedByUsers")
	}
	for _, user := range userList {
		usersByID[user.ID] = user
	}
	return usersByID, nil
}

// SearchImages matches a free-text query against image captions via
// Elasticsearch, ordered by relevance then recency. It shares Explore's cursor
// pagination, so results page through without duplicates.
func (u *ImageUsecaseImpl) SearchImages(ctx context.Context, req dto.SearchImagesRequest) (dto.SearchImagesResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.SearchImagesResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).SearchImages")
	}

	cursor, hasCursor, err := req.Page.DecodeCursor()
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.SearchImagesResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).SearchImages")
	}

	var cursorCreatedAt time.Time
	var cursorID int64
	if hasCursor {
		cursorCreatedAt = cursor.CreatedAt
		cursorID = cursor.ID
	}

	limit := req.Page.NormalizedLimit()

	// Elasticsearch is the source of truth here; fetch one extra hit to know
	// whether a further page exists.
	imageList := entity.ImageList{}
	err = u.ImageSearch.SearchImagesByCaption(ctx, &imageList, req.Query, cursorCreatedAt, cursorID, limit+1)
	if err != nil {
		return dto.SearchImagesResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).SearchImages")
	}

	imageList = liveImages(imageList)

	hasMore := len(imageList) > limit
	if hasMore {
		imageList = imageList[:limit]
	}

	res := dto.ImageResponseList{}
	converter.EntityImageListToDtoImageResponseList(imageList, &res)

	var lastCreatedAt time.Time
	var lastID int64
	if len(imageList) > 0 {
		last := imageList[len(imageList)-1]
		lastCreatedAt = last.CreatedAt
		lastID = last.ID
	}

	return dto.PageFrom(res, hasMore, lastCreatedAt, lastID), nil
}

func (u *ImageUsecaseImpl) SyncImageToElasticsearch(ctx context.Context, req dto.SyncImageToElasticsearchRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).SyncImageToElasticsearch")
	}

	// An upload event can be delivered after the image was already deleted. The
	// table is the authority: indexing the event as-is would resurrect a document
	// that the delete path just removed, and the image would show up in Explore
	// again. A row that is gone (soft-deleted included) is therefore not indexed.
	image := entity.Image{}
	err = u.ImageRepository.FindByID(ctx, u.DB, &image, req.ID)
	if err != nil {
		if errkit.GetHTTPError(err).HTTPCode == http.StatusNotFound {
			return nil
		}
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).SyncImageToElasticsearch")
	}

	imageDocument := dto.ImageDocument{}
	converter.DtoSyncImageToElasticsearchRequestToDtoImageDocument(req, &imageDocument)

	err = u.ImageSearch.IndexImage(ctx, &imageDocument)
	if err != nil {
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).SyncImageToElasticsearch")
	}

	return nil
}

// SyncMentions rebuilds the mention notifications for one image caption or
// comment. The text is re-read from the database so an edit replaces the old
// set and a delete (row gone) clears it, even if events arrive out of order.
func (u *ImageUsecaseImpl) SyncMentions(ctx context.Context, req dto.SyncMentionsRequest) error {
	var text string
	var imageID int64
	var actorID int64

	switch req.SourceType {
	case entity.NotificationSourceImage:
		image := entity.Image{}
		err := u.ImageRepository.FindByID(ctx, u.DB, &image, req.SourceID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return u.syncResolvedMentions(ctx, req, 0, 0, nil)
			}
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).SyncMentions")
		}
		text, imageID, actorID = image.Caption, image.ID, image.UserID
	case entity.NotificationSourceComment:
		comment := entity.Comment{}
		err := u.CommentRepository.FindByID(ctx, u.DB, &comment, req.SourceID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return u.syncResolvedMentions(ctx, req, 0, 0, nil)
			}
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).SyncMentions")
		}
		text, imageID, actorID = comment.Comment, comment.ImageID, comment.UserID
	default:
		err := errors.New("unknown mention source type")
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).SyncMentions")
	}

	userIDs, err := u.resolveMentionedUserIDs(ctx, mention.Extract(text))
	if err != nil {
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).SyncMentions")
	}

	return u.syncResolvedMentions(ctx, req, imageID, actorID, userIDs)
}

// resolveMentionedUserIDs keeps only handles that belong to an existing user.
// Unknown handles are ignored rather than surfacing an error.
func (u *ImageUsecaseImpl) resolveMentionedUserIDs(ctx context.Context, usernames []string) ([]int64, error) {
	if len(usernames) == 0 {
		return nil, nil
	}

	users := entity.UserList{}
	err := u.UserRepository.FindByUsernames(ctx, u.DB, &users, usernames)
	if err != nil {
		return nil, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).resolveMentionedUserIDs")
	}

	userIDs := make([]int64, 0, len(users))
	for i := range users {
		userIDs = append(userIDs, users[i].ID)
	}
	return userIDs, nil
}

func (u *ImageUsecaseImpl) syncResolvedMentions(ctx context.Context, req dto.SyncMentionsRequest, imageID int64, actorID int64, userIDs []int64) error {
	syncReq := dto.SyncNotificationMentionsRequest{
		SourceType: req.SourceType,
		SourceID:   req.SourceID,
		ActorID:    actorID,
		ImageID:    imageID,
		UserIDs:    userIDs,
	}
	err := u.NotifUsecase.SyncMentions(ctx, syncReq)
	if err != nil {
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).syncResolvedMentions")
	}
	return nil
}

func (u *ImageUsecaseImpl) sendMentionSync(ctx context.Context, db *gorm.DB, sourceType string, sourceID int64) error {
	event := dto.MentionSyncEvent{SourceType: sourceType, SourceID: sourceID}
	err := u.ImageProducer.SendMentionSync(ctx, db, &event)
	if err != nil {
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).sendMentionSync")
	}
	return nil
}

func (u *ImageUsecaseImpl) Unlike(ctx context.Context, req dto.UnlikeImageRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).Unlike")
	}

	userAuth := ctxuserauth.Get(ctx)

	event := dto.ImageLikedEvent{
		UserID:  userAuth.ID,
		ImageID: req.ImageID,
	}

	err = u.DB.Transaction(func(tx *gorm.DB) error {
		deleted, err := u.LikeRepository.DeleteByUserIDAndImageID(ctx, tx, userAuth.ID, req.ImageID)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).Unlike")
		}
		if deleted == 0 {
			err := errors.New("like not found")
			err = errkit.SetCode(err, http.StatusNotFound)
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).Unlike")
		}

		// One decrement per row actually removed: rows left over from before the
		// active-edge unique index can be more than one, and a single decrement
		// would leave like_count permanently inflated.
		event.Count = -int(deleted)

		err = u.ImageProducer.SendImageLiked(ctx, tx, &event)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).Unlike")
		}

		return nil
	})
	if err != nil {
		return err
	}

	return nil
}

func (u *ImageUsecaseImpl) UpdateImage(ctx context.Context, req dto.UpdateImageRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).UpdateImage")
	}

	userAuth := ctxuserauth.Get(ctx)

	image := entity.Image{}
	err = u.ImageRepository.FindByID(ctx, u.DB, &image, req.ID)
	if err != nil {
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).UpdateImage")
	}

	if image.UserID != userAuth.ID {
		err := errors.New("only the owner may edit this image")
		err = errkit.SetCode(err, http.StatusForbidden)
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).UpdateImage")
	}

	// The caption and its derived hashtag links move together: a reader must
	// never see the new tags on the old caption, or the reverse.
	tagsProvided := req.TaggedUserIDs != nil || req.Tags != nil
	taggedUserIDs := []int64{}

	err = u.DB.Transaction(func(tx *gorm.DB) error {
		err := u.ImageRepository.UpdateCaptionByID(ctx, tx, req.ID, req.Caption)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).UpdateImage")
		}

		if tagsProvided {
			taggedUserIDs, err = u.replaceImageTags(ctx, tx, req.ID, imageTagsFromRequest(req.TaggedUserIDs, req.Tags))
			if err != nil {
				return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).UpdateImage")
			}
		}

		syncReq := dto.SyncImageHashtagsRequest{ImageID: req.ID, Caption: req.Caption}
		err = u.HashtagUsecase.SyncImageHashtags(ctx, tx, syncReq)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).UpdateImage")
		}

		err = u.sendMentionSync(ctx, tx, entity.NotificationSourceImage, req.ID)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).UpdateImage")
		}

		return nil
	})
	if err != nil {
		return err
	}

	if tagsProvided {
		err = u.syncTagNotifications(ctx, image.ID, userAuth.ID, taggedUserIDs)
		if err != nil {
			return err
		}
	}

	return nil
}

func (u *ImageUsecaseImpl) UpdateImageComment(ctx context.Context, req dto.UpdateImageCommentRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).UpdateImageComment")
	}

	userAuth := ctxuserauth.Get(ctx)

	comment := entity.Comment{}
	err = u.CommentRepository.FindByID(ctx, u.DB, &comment, req.CommentID)
	if err != nil {
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).UpdateImageComment")
	}

	if comment.ImageID != req.ImageID {
		err := errors.New("comment does not belong to this image")
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).UpdateImageComment")
	}

	if comment.UserID != userAuth.ID {
		err := errors.New("only the comment owner may edit this comment")
		err = errkit.SetCode(err, http.StatusForbidden)
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).UpdateImageComment")
	}

	err = u.DB.Transaction(func(tx *gorm.DB) error {
		err := u.CommentRepository.UpdateCommentByID(ctx, tx, req.CommentID, req.Comment)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).UpdateImageComment")
		}

		err = u.sendMentionSync(ctx, tx, entity.NotificationSourceComment, req.CommentID)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).UpdateImageComment")
		}

		return nil
	})
	if err != nil {
		return err
	}

	return nil
}

const presignUploadExpiry = 15 * time.Minute

// Only raster formats are presigned. HTML and SVG are excluded on purpose: they
// execute script when served from the object origin.
var allowedUploadContentTypes = map[string]struct{}{
	"image/jpeg": {},
	"image/png":  {},
	"image/webp": {},
	"image/gif":  {},
}

func (u *ImageUsecaseImpl) PresignUpload(ctx context.Context, req dto.PresignUploadImageRequest) (dto.PresignUploadImageResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.PresignUploadImageResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).PresignUpload")
	}

	if _, ok := allowedUploadContentTypes[strings.ToLower(req.ContentType)]; !ok {
		err := errors.New("unsupported content type")
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.PresignUploadImageResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).PresignUpload")
	}

	// Reject an over-cap upload before a URL is minted. The declared size is
	// signed into the URL, and the object HEAD at confirm re-checks the real
	// size, so a client that under-declares gains nothing.
	if maxBytes := u.Cfg.GetImageMaxUploadBytes(); maxBytes > 0 && req.Size > maxBytes {
		err := errors.New("declared upload size exceeds the maximum")
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.PresignUploadImageResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).PresignUpload")
	}

	s3PresignReq := dto.S3PresignUploadRequest{ExpiresIn: presignUploadExpiry}
	converter.DtoPresignUploadImageRequestToDtoS3PresignUploadRequest(ctx, req, &s3PresignReq)

	presigned, err := u.S3Client.PresignUploadImage(ctx, s3PresignReq)
	if err != nil {
		return dto.PresignUploadImageResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).PresignUpload")
	}

	res := dto.PresignUploadImageResponse{
		UploadURL: presigned.UploadURL,
		Key:       presigned.Key,
		URL:       s3key.ImageURL(u.Cfg.GetAWSBaseEndpoint(), presigned.Key),
	}

	return res, nil
}

func (u *ImageUsecaseImpl) ConfirmUpload(ctx context.Context, req dto.ConfirmUploadImageRequest) (dto.ImageResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ImageResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).ConfirmUpload")
	}

	userAuth := ctxuserauth.Get(ctx)
	if userAuth == nil || userAuth.Username == "" || !s3key.OwnedBy(req.Key, userAuth.Username) {
		err := errors.New("upload key does not belong to the authenticated user")
		err = errkit.SetCode(err, http.StatusForbidden)
		return dto.ImageResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).ConfirmUpload")
	}

	exists, err := u.S3Client.ObjectExists(ctx, dto.S3ObjectExistsRequest{Key: req.Key})
	if err != nil {
		return dto.ImageResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).ConfirmUpload")
	}
	if !exists.Exists {
		err = errkit.SetCode(errors.New("upload not found in storage"), http.StatusBadRequest)
		return dto.ImageResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).ConfirmUpload")
	}
	if exists.Size > u.Cfg.GetImageMaxUploadBytes() {
		err := errors.New("uploaded object exceeds the maximum size")
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ImageResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).ConfirmUpload")
	}

	image := entity.Image{
		UserID:  userAuth.ID,
		Caption: req.Caption,
		URL:     s3key.ImageURL(u.Cfg.GetAWSBaseEndpoint(), req.Key),
	}

	tags := imageTagsFromRequest(req.TaggedUserIDs, req.Tags)
	taggedUserIDs := []int64{}

	err = u.DB.Transaction(func(tx *gorm.DB) error {
		err := u.ImageRepository.Create(ctx, tx, &image)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).ConfirmUpload")
		}

		if len(tags) > 0 {
			taggedUserIDs, err = u.replaceImageTags(ctx, tx, image.ID, tags)
			if err != nil {
				return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).ConfirmUpload")
			}
		}

		syncReq := dto.SyncImageHashtagsRequest{ImageID: image.ID, Caption: image.Caption}
		err = u.HashtagUsecase.SyncImageHashtags(ctx, tx, syncReq)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).ConfirmUpload")
		}

		event := dto.ImageUploadedEvent{}
		converter.EntityImageToDtoImageUploadedEvent(image, &event)

		err = u.ImageProducer.SendImageUploaded(ctx, tx, &event)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).ConfirmUpload")
		}

		err = u.sendMentionSync(ctx, tx, entity.NotificationSourceImage, image.ID)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).ConfirmUpload")
		}

		return nil
	})
	if err != nil {
		dupErr := err
		// A repeat confirm of the same object collides with the partial unique
		// index on images(url). The upload is already recorded, so answer with
		// that row instead of failing. The same branch absorbs the concurrent
		// double-confirm race: one transaction inserts, the other lands here.
		if errors.Is(dupErr, gorm.ErrDuplicatedKey) {
			return u.confirmedImageByURL(ctx, image.URL, dupErr)
		}
		return dto.ImageResponse{}, errkit.AddFuncName(dupErr, "imageusecase.(*ImageUsecaseImpl).ConfirmUpload")
	}

	if len(taggedUserIDs) > 0 {
		err = u.syncTagNotifications(ctx, image.ID, userAuth.ID, taggedUserIDs)
		if err != nil {
			return dto.ImageResponse{}, err
		}
	}

	res := dto.ImageResponse{}
	converter.EntityImageToDtoImageResponse(image, &res)

	return res, nil
}

// confirmedImageByURL returns the already-confirmed image for an object URL. If
// no live row carries the URL, the duplicate-key error came from something else,
// so the original error is propagated.
func (u *ImageUsecaseImpl) confirmedImageByURL(ctx context.Context, url string, cause error) (dto.ImageResponse, error) {
	// GORM's soft-delete scope keeps this to live rows, which is what the
	// partial unique index covers.
	existing := entity.Image{}
	err := u.DB.WithContext(ctx).Where(column.URL.Eq(url)).Take(&existing).Error
	if err != nil {
		return dto.ImageResponse{}, errkit.AddFuncName(cause, "imageusecase.(*ImageUsecaseImpl).confirmedImageByURL")
	}

	res := dto.ImageResponse{}
	converter.EntityImageToDtoImageResponse(existing, &res)

	return res, nil
}
