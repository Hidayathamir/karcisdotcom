package storyusecase

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/converter"
	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/pkg/constant/bucketname"
	"github.com/Hidayathamir/karcisdotcom/pkg/constant/s3key"
	"github.com/Hidayathamir/karcisdotcom/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/karcisdotcom/pkg/errkit"
	"github.com/Hidayathamir/karcisdotcom/pkg/validatorkit"
	"gorm.io/gorm"
)

// storyTTL is how long a story stays visible; Instagram-style stories expire
// after a day.
const storyTTL = 24 * time.Hour

func (u *StoryUsecaseImpl) Create(ctx context.Context, req dto.CreateStoryRequest) (dto.StoryResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.StoryResponse{}, errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).Create")
	}

	userAuth := ctxuserauth.Get(ctx)
	if userAuth == nil || userAuth.Username == "" {
		err := errors.New("unauthenticated")
		err = errkit.SetCode(err, http.StatusUnauthorized)
		return dto.StoryResponse{}, errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).Create")
	}

	if !s3key.OwnedBy(req.Key, userAuth.Username) {
		err := errors.New("upload key does not belong to the authenticated user")
		err = errkit.SetCode(err, http.StatusForbidden)
		return dto.StoryResponse{}, errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).Create")
	}

	exists, err := u.S3Client.ObjectExists(ctx, dto.S3ObjectExistsRequest(req))
	if err != nil {
		return dto.StoryResponse{}, errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).Create")
	}
	if !exists.Exists {
		err = errkit.SetCode(errors.New("upload not found in storage"), http.StatusBadRequest)
		return dto.StoryResponse{}, errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).Create")
	}
	if exists.Size > u.Cfg.GetImageMaxUploadBytes() {
		err := errors.New("uploaded object exceeds the maximum size")
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.StoryResponse{}, errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).Create")
	}

	story := entity.Story{
		UserID:    userAuth.ID,
		ImageURL:  s3key.ImageURL(u.Cfg.GetAWSBaseEndpoint(), req.Key),
		ExpiresAt: time.Now().Add(storyTTL),
	}

	err = u.StoryRepository.Create(ctx, u.DB, &story)
	if err != nil {
		return dto.StoryResponse{}, errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).Create")
	}

	res := dto.StoryResponse{}
	converter.EntityStoryToDtoStoryResponse(story, &res)
	// The author never gets a view row for their own story, so it is seen by
	// definition — otherwise their just-posted story would look unwatched.
	res.Seen = true

	return res, nil
}

func (u *StoryUsecaseImpl) Delete(ctx context.Context, req dto.DeleteStoryRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).Delete")
	}

	userAuth := ctxuserauth.Get(ctx)

	story := entity.Story{}
	err = u.StoryRepository.FindByID(ctx, u.DB, &story, req.ID)
	if err != nil {
		return errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).Delete")
	}

	if userAuth == nil || story.UserID != userAuth.ID {
		err := errors.New("only the owner may delete this story")
		err = errkit.SetCode(err, http.StatusForbidden)
		return errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).Delete")
	}

	// The row and its object go together: a storage failure rolls the soft
	// delete back, so deleting never leaks an object with no row pointing at it.
	err = u.DB.Transaction(func(tx *gorm.DB) error {
		err := u.StoryRepository.DeleteByID(ctx, tx, &story)
		if err != nil {
			return errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).Delete")
		}

		_, err = u.S3Client.DeleteObject(ctx, dto.S3DeleteObjectRequest{
			Bucket: bucketname.Image,
			Key:    s3key.KeyFromImageURL(u.Cfg.GetAWSBaseEndpoint(), story.ImageURL),
		})
		if err != nil {
			return errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).Delete")
		}

		return nil
	})
	if err != nil {
		return err
	}

	return nil
}

func (u *StoryUsecaseImpl) GetByUserID(ctx context.Context, req dto.GetUserStoriesRequest) (dto.UserStoriesResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.UserStoriesResponse{}, errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).GetByUserID")
	}

	storyList := entity.StoryList{}
	err = u.StoryRepository.FindActiveByUserID(ctx, u.DB, &storyList, req.UserID, time.Now())
	if err != nil {
		return dto.UserStoriesResponse{}, errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).GetByUserID")
	}

	res := dto.StoryResponseList{}
	converter.EntityStoryListToDtoStoryResponseList(storyList, &res)

	seen, err := u.seenStoryIDs(ctx, ctxuserauth.Get(ctx), storyList)
	if err != nil {
		return dto.UserStoriesResponse{}, errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).GetByUserID")
	}
	for i := range res {
		_, res[i].Seen = seen[res[i].ID]
	}

	return dto.UserStoriesResponse{Stories: res}, nil
}

// GetViewers lists who has seen the story, newest view first. Only the author
// may read it, so it stays available for stories that already expired —
// expiry hides a story from viewers, not its stats from its owner.
func (u *StoryUsecaseImpl) GetViewers(ctx context.Context, req dto.StoryViewersRequest) (dto.StoryViewersResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.StoryViewersResponse{}, errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).GetViewers")
	}

	userAuth := ctxuserauth.Get(ctx)
	if userAuth == nil {
		err := errors.New("unauthenticated")
		err = errkit.SetCode(err, http.StatusUnauthorized)
		return dto.StoryViewersResponse{}, errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).GetViewers")
	}

	cursor, hasCursor, err := req.Page.DecodeCursor()
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.StoryViewersResponse{}, errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).GetViewers")
	}

	story := entity.Story{}
	err = u.StoryRepository.FindByID(ctx, u.DB, &story, req.StoryID)
	if err != nil {
		return dto.StoryViewersResponse{}, errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).GetViewers")
	}
	if story.UserID != userAuth.ID {
		err := errors.New("only the owner may list viewers of this story")
		err = errkit.SetCode(err, http.StatusForbidden)
		return dto.StoryViewersResponse{}, errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).GetViewers")
	}

	var cursorCreatedAt time.Time
	var cursorID int64
	if hasCursor {
		cursorCreatedAt = cursor.CreatedAt
		cursorID = cursor.ID
	}

	limit := req.Page.NormalizedLimit()
	storyViewerList := entity.StoryViewerList{}
	err = u.StoryViewRepository.FindViewersByStoryID(ctx, u.DB, &storyViewerList, story.ID, cursorCreatedAt, cursorID, limit+1)
	if err != nil {
		return dto.StoryViewersResponse{}, errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).GetViewers")
	}

	hasMore := len(storyViewerList) > limit
	if hasMore {
		storyViewerList = storyViewerList[:limit]
	}

	res := dto.StoryViewerResponseList{}
	converter.EntityStoryViewerListToDtoStoryViewerResponseList(storyViewerList, &res)

	var lastCreatedAt time.Time
	var lastID int64
	if len(storyViewerList) > 0 {
		last := storyViewerList[len(storyViewerList)-1]
		lastCreatedAt = last.SeenAt
		lastID = last.StoryViewID
	}
	return dto.PageFrom(res, hasMore, lastCreatedAt, lastID), nil
}

func (u *StoryUsecaseImpl) List(ctx context.Context) (dto.StoriesResponse, error) {
	userAuth := ctxuserauth.Get(ctx)
	if userAuth == nil {
		return u.groupByUser(ctx, entity.StoryList{})
	}

	storyList := entity.StoryList{}
	err := u.StoryRepository.FindActiveFeedByFollowerID(ctx, u.DB, &storyList, userAuth.ID, time.Now())
	if err != nil {
		return dto.StoriesResponse{}, errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).List")
	}

	return u.groupByUser(ctx, storyList)
}

// groupByUser collapses the flat, newest-first story list into one group per
// author while preserving that order, so the most recently posting author is
// first in the tray.
func (u *StoryUsecaseImpl) groupByUser(ctx context.Context, storyList entity.StoryList) (dto.StoriesResponse, error) {
	res := dto.StoriesResponse{Groups: dto.StoryGroupList{}}
	if len(storyList) == 0 {
		return res, nil
	}

	seen, err := u.seenStoryIDs(ctx, ctxuserauth.Get(ctx), storyList)
	if err != nil {
		return dto.StoriesResponse{}, errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).groupByUser")
	}

	userIDs := []int64{}
	seenUserID := map[int64]struct{}{}
	for _, story := range storyList {
		if _, ok := seenUserID[story.UserID]; ok {
			continue
		}
		seenUserID[story.UserID] = struct{}{}
		userIDs = append(userIDs, story.UserID)
	}

	userList := entity.UserList{}
	err = u.UserRepository.FindByIDs(ctx, u.DB, &userList, userIDs)
	if err != nil {
		return dto.StoriesResponse{}, errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).groupByUser")
	}

	usernameByID := map[int64]string{}
	for _, user := range userList {
		usernameByID[user.ID] = user.Username
	}

	groupIndexByID := map[int64]int{}
	for _, story := range storyList {
		groupIndex, ok := groupIndexByID[story.UserID]
		if !ok {
			res.Groups = append(res.Groups, dto.StoryGroup{
				UserID:   story.UserID,
				Username: usernameByID[story.UserID],
			})
			groupIndex = len(res.Groups) - 1
			groupIndexByID[story.UserID] = groupIndex
		}

		storyRes := dto.StoryResponse{}
		converter.EntityStoryToDtoStoryResponse(story, &storyRes)
		_, storyRes.Seen = seen[story.ID]
		res.Groups[groupIndex].Stories = append(res.Groups[groupIndex].Stories, storyRes)
	}

	return res, nil
}

// MarkSeen records that the caller has seen the story. It is idempotent
// because a view is unique per (story, viewer), and a no-op for the author,
// who never appears in their own viewer list.
func (u *StoryUsecaseImpl) MarkSeen(ctx context.Context, req dto.MarkStorySeenRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).MarkSeen")
	}

	userAuth := ctxuserauth.Get(ctx)
	if userAuth == nil {
		err := errors.New("unauthenticated")
		err = errkit.SetCode(err, http.StatusUnauthorized)
		return errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).MarkSeen")
	}

	story := entity.Story{}
	err = u.StoryRepository.FindByID(ctx, u.DB, &story, req.ID)
	if err != nil {
		return errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).MarkSeen")
	}

	// Checked before expiry so the author's call is a no-op even for their own
	// expired story.
	if story.UserID == userAuth.ID {
		return nil
	}

	// A viewer cannot reach an expired story through any listing, so marking one
	// seen is a miss rather than a validation error.
	if !story.ExpiresAt.After(time.Now()) {
		err := errors.New("story is no longer active")
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).MarkSeen")
	}

	storyView := entity.StoryView{
		StoryID:      story.ID,
		ViewerUserID: userAuth.ID,
	}
	_, err = u.StoryViewRepository.CreateIfAbsent(ctx, u.DB, &storyView)
	if err != nil {
		return errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).MarkSeen")
	}
	return nil
}

// seenStoryIDs returns the ids of the caller's stories that already have a view
// row. The caller's own stories are added without a query: marking your own
// story seen is a no-op, so otherwise they would always look unseen to their
// author.
func (u *StoryUsecaseImpl) seenStoryIDs(ctx context.Context, viewer *dto.UserAuth, storyList entity.StoryList) (map[int64]struct{}, error) {
	seen := make(map[int64]struct{}, len(storyList))
	if viewer == nil || len(storyList) == 0 {
		return seen, nil
	}

	storyIDs := make([]int64, 0, len(storyList))
	for i := range storyList {
		if storyList[i].UserID == viewer.ID {
			seen[storyList[i].ID] = struct{}{}
			continue
		}
		storyIDs = append(storyIDs, storyList[i].ID)
	}
	if len(storyIDs) == 0 {
		return seen, nil
	}

	seenStoryIDs, err := u.StoryViewRepository.FindSeenStoryIDsByViewerID(ctx, u.DB, storyIDs, viewer.ID)
	if err != nil {
		return nil, errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).seenStoryIDs")
	}
	for _, storyID := range seenStoryIDs {
		seen[storyID] = struct{}{}
	}
	return seen, nil
}
