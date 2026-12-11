package savedusecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/internal/mock"
	"github.com/Hidayathamir/karcisdotcom/internal/outbound/repository"
	"github.com/Hidayathamir/karcisdotcom/internal/usecase/savedusecase"
	"github.com/Hidayathamir/karcisdotcom/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/karcisdotcom/pkg/errkit"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestSavedUsecaseImpl_List_Success(t *testing.T) {
	SavedRepository := &mock.SavedRepositoryMock{}

	u := &savedusecase.SavedUsecaseImpl{
		SavedRepository: SavedRepository,
	}

	now := time.Now()
	var gotUserID int64
	var gotLimit int
	SavedRepository.FindImagesByUserIDFunc = func(ctx context.Context, db *gorm.DB, savedImageList *entity.SavedImageList, userID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		gotUserID = userID
		gotLimit = limit
		*savedImageList = entity.SavedImageList{
			{Image: entity.Image{ID: 12, Caption: "newest"}, SavedPostID: 30, SavedAt: now},
			{Image: entity.Image{ID: 11, Caption: "middle"}, SavedPostID: 20, SavedAt: now.Add(-time.Minute)},
			{Image: entity.Image{ID: 10, Caption: "oldest"}, SavedPostID: 10, SavedAt: now.Add(-2 * time.Minute)},
		}
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	res, err := u.List(ctx, dto.SavedPostsRequest{Page: dto.PageRequest{Limit: 2}})

	require.Nil(t, err)
	require.Len(t, res.Data, 2)
	assert.Equal(t, int64(12), res.Data[0].ID)
	assert.Equal(t, int64(11), res.Data[1].ID)
	assert.NotEmpty(t, res.NextCursor)
	assert.Equal(t, int64(7), gotUserID)
	assert.Equal(t, 3, gotLimit, "the usecase must fetch limit+1 to detect a further page")
}

func TestSavedUsecaseImpl_List_Success_LastPage(t *testing.T) {
	SavedRepository := &mock.SavedRepositoryMock{}

	u := &savedusecase.SavedUsecaseImpl{
		SavedRepository: SavedRepository,
	}

	SavedRepository.FindImagesByUserIDFunc = func(ctx context.Context, db *gorm.DB, savedImageList *entity.SavedImageList, userID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		*savedImageList = entity.SavedImageList{
			{Image: entity.Image{ID: 12}, SavedPostID: 30, SavedAt: time.Now()},
		}
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	res, err := u.List(ctx, dto.SavedPostsRequest{Page: dto.PageRequest{Limit: 2}})

	require.Nil(t, err)
	require.Len(t, res.Data, 1)
	assert.Empty(t, res.NextCursor)
}

func TestSavedUsecaseImpl_List_Success_Empty(t *testing.T) {
	SavedRepository := &mock.SavedRepositoryMock{}

	u := &savedusecase.SavedUsecaseImpl{
		SavedRepository: SavedRepository,
	}

	SavedRepository.FindImagesByUserIDFunc = func(ctx context.Context, db *gorm.DB, savedImageList *entity.SavedImageList, userID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	res, err := u.List(ctx, dto.SavedPostsRequest{})

	require.Nil(t, err)
	assert.Empty(t, res.Data)
	assert.Empty(t, res.NextCursor)
}

func TestSavedUsecaseImpl_List_Fail_DecodeCursor(t *testing.T) {
	u := &savedusecase.SavedUsecaseImpl{}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	_, err := u.List(ctx, dto.SavedPostsRequest{Page: dto.PageRequest{Cursor: "not-a-cursor"}})

	require.NotNil(t, err)
}

func TestSavedUsecaseImpl_List_Fail_Find(t *testing.T) {
	SavedRepository := &mock.SavedRepositoryMock{}

	u := &savedusecase.SavedUsecaseImpl{
		SavedRepository: SavedRepository,
	}

	SavedRepository.FindImagesByUserIDFunc = func(ctx context.Context, db *gorm.DB, savedImageList *entity.SavedImageList, userID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		return assert.AnError
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	_, err := u.List(ctx, dto.SavedPostsRequest{})

	require.ErrorIs(t, err, assert.AnError)
}

func TestSavedUsecaseImpl_Save_Success(t *testing.T) {
	SavedRepository := &mock.SavedRepositoryMock{}
	ImageRepository := &mock.ImageRepositoryMock{}

	u := &savedusecase.SavedUsecaseImpl{
		SavedRepository: SavedRepository,
		ImageRepository: ImageRepository,
	}

	ImageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		return nil
	}

	var got *entity.SavedPost
	SavedRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, savedPost *entity.SavedPost) error {
		got = savedPost
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	err := u.Save(ctx, dto.SaveImageRequest{ImageID: 100})

	require.Nil(t, err)
	require.NotNil(t, got)
	assert.Equal(t, int64(7), got.UserID)
	assert.Equal(t, int64(100), got.ImageID)
}

func TestSavedUsecaseImpl_Save_Success_AlreadyExists(t *testing.T) {
	SavedRepository := &mock.SavedRepositoryMock{}
	ImageRepository := &mock.ImageRepositoryMock{}

	u := &savedusecase.SavedUsecaseImpl{
		SavedRepository: SavedRepository,
		ImageRepository: ImageRepository,
	}

	ImageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		return nil
	}

	SavedRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, savedPost *entity.SavedPost) error {
		return errkit.AddFuncName(repository.ErrAlreadyExists, "savedusecase_test.TestSavedUsecaseImpl_Save_Success_AlreadyExists")
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	err := u.Save(ctx, dto.SaveImageRequest{ImageID: 100})

	require.Nil(t, err)
}

func TestSavedUsecaseImpl_Save_Fail_ValidateStruct(t *testing.T) {
	u := &savedusecase.SavedUsecaseImpl{}

	err := u.Save(context.Background(), dto.SaveImageRequest{})

	require.NotNil(t, err)
	var verrs validator.ValidationErrors
	require.ErrorAs(t, err, &verrs)
}

func TestSavedUsecaseImpl_Save_Fail_ImageNotFound(t *testing.T) {
	SavedRepository := &mock.SavedRepositoryMock{}
	ImageRepository := &mock.ImageRepositoryMock{}

	u := &savedusecase.SavedUsecaseImpl{
		SavedRepository: SavedRepository,
		ImageRepository: ImageRepository,
	}

	ImageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		return assert.AnError
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	err := u.Save(ctx, dto.SaveImageRequest{ImageID: 100})

	require.ErrorIs(t, err, assert.AnError)
}

func TestSavedUsecaseImpl_Save_Fail_Create(t *testing.T) {
	SavedRepository := &mock.SavedRepositoryMock{}
	ImageRepository := &mock.ImageRepositoryMock{}

	u := &savedusecase.SavedUsecaseImpl{
		SavedRepository: SavedRepository,
		ImageRepository: ImageRepository,
	}

	ImageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		return nil
	}

	SavedRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, savedPost *entity.SavedPost) error {
		return assert.AnError
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	err := u.Save(ctx, dto.SaveImageRequest{ImageID: 100})

	require.ErrorIs(t, err, assert.AnError)
}

func TestSavedUsecaseImpl_Unsave_Success(t *testing.T) {
	SavedRepository := &mock.SavedRepositoryMock{}

	u := &savedusecase.SavedUsecaseImpl{
		SavedRepository: SavedRepository,
	}

	var gotUserID, gotImageID int64
	SavedRepository.DeleteByUserIDAndImageIDFunc = func(ctx context.Context, db *gorm.DB, userID int64, imageID int64) (int64, error) {
		gotUserID, gotImageID = userID, imageID
		return 1, nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	err := u.Unsave(ctx, dto.UnsaveImageRequest{ImageID: 100})

	require.Nil(t, err)
	assert.Equal(t, int64(7), gotUserID)
	assert.Equal(t, int64(100), gotImageID)
}

func TestSavedUsecaseImpl_Unsave_Success_NotSaved(t *testing.T) {
	SavedRepository := &mock.SavedRepositoryMock{}

	u := &savedusecase.SavedUsecaseImpl{
		SavedRepository: SavedRepository,
	}

	SavedRepository.DeleteByUserIDAndImageIDFunc = func(ctx context.Context, db *gorm.DB, userID int64, imageID int64) (int64, error) {
		return 0, nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	err := u.Unsave(ctx, dto.UnsaveImageRequest{ImageID: 100})

	require.Nil(t, err)
}

func TestSavedUsecaseImpl_Unsave_Fail_ValidateStruct(t *testing.T) {
	u := &savedusecase.SavedUsecaseImpl{}

	err := u.Unsave(context.Background(), dto.UnsaveImageRequest{})

	require.NotNil(t, err)
	var verrs validator.ValidationErrors
	require.ErrorAs(t, err, &verrs)
}

func TestSavedUsecaseImpl_Unsave_Fail_Delete(t *testing.T) {
	SavedRepository := &mock.SavedRepositoryMock{}

	u := &savedusecase.SavedUsecaseImpl{
		SavedRepository: SavedRepository,
	}

	SavedRepository.DeleteByUserIDAndImageIDFunc = func(ctx context.Context, db *gorm.DB, userID int64, imageID int64) (int64, error) {
		return 0, assert.AnError
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	err := u.Unsave(ctx, dto.UnsaveImageRequest{ImageID: 100})

	require.ErrorIs(t, err, assert.AnError)
}
