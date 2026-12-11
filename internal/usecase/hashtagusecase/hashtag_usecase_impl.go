package hashtagusecase

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/converter"
	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/pkg/errkit"
	"github.com/Hidayathamir/karcisdotcom/pkg/hashtag"
	"github.com/Hidayathamir/karcisdotcom/pkg/validatorkit"
	"gorm.io/gorm"
)

// GetImagesByTag returns the newest images carrying one hashtag. An unknown tag
// is a 404 rather than an empty page, so a client can tell a typo from a tag
// that simply has no posts yet.
func (u *HashtagUsecaseImpl) GetImagesByTag(ctx context.Context, req dto.HashtagImagesRequest) (dto.HashtagImagesResponse, error) {
	tagName, ok := hashtag.Normalize(req.Tag)
	if !ok {
		err := errors.New("invalid hashtag")
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.HashtagImagesResponse{}, errkit.AddFuncName(err, "hashtagusecase.(*HashtagUsecaseImpl).GetImagesByTag")
	}
	req.Tag = tagName

	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.HashtagImagesResponse{}, errkit.AddFuncName(err, "hashtagusecase.(*HashtagUsecaseImpl).GetImagesByTag")
	}

	cursor, hasCursor, err := req.Page.DecodeCursor()
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.HashtagImagesResponse{}, errkit.AddFuncName(err, "hashtagusecase.(*HashtagUsecaseImpl).GetImagesByTag")
	}

	var cursorCreatedAt time.Time
	var cursorID int64
	if hasCursor {
		cursorCreatedAt = cursor.CreatedAt
		cursorID = cursor.ID
	}

	hashtagRow := entity.Hashtag{}
	err = u.HashtagRepository.FindByName(ctx, u.DB, &hashtagRow, req.Tag)
	if err != nil {
		return dto.HashtagImagesResponse{}, errkit.AddFuncName(err, "hashtagusecase.(*HashtagUsecaseImpl).GetImagesByTag")
	}

	limit := req.Page.NormalizedLimit()

	// fetch one extra row to know whether a further page exists.
	imageList := entity.ImageList{}
	err = u.HashtagRepository.FindImagesByHashtagID(ctx, u.DB, &imageList, hashtagRow.ID, cursorCreatedAt, cursorID, limit+1)
	if err != nil {
		return dto.HashtagImagesResponse{}, errkit.AddFuncName(err, "hashtagusecase.(*HashtagUsecaseImpl).GetImagesByTag")
	}

	hasMore := len(imageList) > limit
	if hasMore {
		imageList = imageList[:limit]
	}

	var lastCreatedAt time.Time
	var lastID int64
	if len(imageList) > 0 {
		last := imageList[len(imageList)-1]
		lastCreatedAt = last.CreatedAt
		lastID = last.ID
	}

	res := dto.HashtagImagesResponse{}
	converter.EntityImageListToDtoHashtagImagesResponse(imageList, req.Tag, hasMore, lastCreatedAt, lastID, &res)

	return res, nil
}

// RemoveImageHashtags drops an image's links; the shared hashtag rows stay so
// other posts and the tag page keep working.
func (u *HashtagUsecaseImpl) RemoveImageHashtags(ctx context.Context, db *gorm.DB, req dto.RemoveImageHashtagsRequest) error {
	err := u.HashtagRepository.DeleteImageHashtagsByImageID(ctx, db, req.ImageID)
	if err != nil {
		return errkit.AddFuncName(err, "hashtagusecase.(*HashtagUsecaseImpl).RemoveImageHashtags")
	}
	return nil
}

// SyncImageHashtags makes the image's hashtag links match its caption: tags are
// re-parsed, unknown tags are created, and links the caption no longer mentions
// are dropped. It is idempotent, so a repeat confirm or a caption edit that
// keeps the same tags rewrites the same rows.
func (u *HashtagUsecaseImpl) SyncImageHashtags(ctx context.Context, db *gorm.DB, req dto.SyncImageHashtagsRequest) error {
	hashtagList := entity.HashtagList{}
	converter.DtoHashtagNamesToEntityHashtagList(hashtag.Extract(req.Caption), &hashtagList)

	err := u.HashtagRepository.UpsertByNames(ctx, db, &hashtagList)
	if err != nil {
		return errkit.AddFuncName(err, "hashtagusecase.(*HashtagUsecaseImpl).SyncImageHashtags")
	}

	hashtagIDs := make([]int64, 0, len(hashtagList))
	for _, hashtagRow := range hashtagList {
		hashtagIDs = append(hashtagIDs, hashtagRow.ID)
	}

	err = u.HashtagRepository.ReplaceImageHashtags(ctx, db, req.ImageID, hashtagIDs)
	if err != nil {
		return errkit.AddFuncName(err, "hashtagusecase.(*HashtagUsecaseImpl).SyncImageHashtags")
	}

	return nil
}
