package repostusecase

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/converter"
	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/internal/outbound/repository"
	"github.com/Hidayathamir/karcisdotcom/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/karcisdotcom/pkg/errkit"
	"github.com/Hidayathamir/karcisdotcom/pkg/validatorkit"
)

func (u *RepostUsecaseImpl) List(ctx context.Context, req dto.RepostsRequest) (dto.RepostsResponse, error) {
	cursor, hasCursor, err := req.Page.DecodeCursor()
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.RepostsResponse{}, errkit.AddFuncName(err, "repostusecase.(*RepostUsecaseImpl).List")
	}

	var cursorCreatedAt time.Time
	var cursorID int64
	if hasCursor {
		cursorCreatedAt = cursor.CreatedAt
		cursorID = cursor.ID
	}

	user := entity.User{}
	err = u.UserRepository.FindByID(ctx, u.DB, &user, req.UserID)
	if err != nil {
		return dto.RepostsResponse{}, errkit.AddFuncName(err, "repostusecase.(*RepostUsecaseImpl).List")
	}

	limit := req.Page.NormalizedLimit()

	// fetch one extra row to know whether a further page exists.
	activityList := entity.ImageActivityList{}
	err = u.RepostRepository.FindRepostedImagesByUserID(ctx, u.DB, &activityList, req.UserID, cursorCreatedAt, cursorID, limit+1)
	if err != nil {
		return dto.RepostsResponse{}, errkit.AddFuncName(err, "repostusecase.(*RepostUsecaseImpl).List")
	}

	hasMore := len(activityList) > limit
	if hasMore {
		activityList = activityList[:limit]
	}

	usersByID := map[int64]entity.User{user.ID: user}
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

func (u *RepostUsecaseImpl) Repost(ctx context.Context, req dto.RepostImageRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "repostusecase.(*RepostUsecaseImpl).Repost")
	}

	// FindByID excludes soft-deleted images, so a deleted original cannot be
	// reposted.
	image := entity.Image{}
	err = u.ImageRepository.FindByID(ctx, u.DB, &image, req.ImageID)
	if err != nil {
		return errkit.AddFuncName(err, "repostusecase.(*RepostUsecaseImpl).Repost")
	}

	repost := entity.Repost{}
	converter.DtoRepostImageRequestToEntityRepost(ctx, req, &repost)

	err = u.RepostRepository.Create(ctx, u.DB, &repost)
	if errors.Is(err, repository.ErrAlreadyExists) {
		// Already reposted: the unique constraint made the insert a no-op, which
		// is the desired idempotent result.
		return nil
	}
	if err != nil {
		return errkit.AddFuncName(err, "repostusecase.(*RepostUsecaseImpl).Repost")
	}

	return nil
}

func (u *RepostUsecaseImpl) Unrepost(ctx context.Context, req dto.UnrepostImageRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "repostusecase.(*RepostUsecaseImpl).Unrepost")
	}

	userAuth := ctxuserauth.Get(ctx)

	_, err = u.RepostRepository.DeleteByUserIDAndImageID(ctx, u.DB, userAuth.ID, req.ImageID)
	if err != nil {
		return errkit.AddFuncName(err, "repostusecase.(*RepostUsecaseImpl).Unrepost")
	}

	return nil
}
