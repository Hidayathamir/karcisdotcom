package storyusecase_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/config"
	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/internal/mock"
	"github.com/Hidayathamir/karcisdotcom/internal/usecase/storyusecase"
	"github.com/Hidayathamir/karcisdotcom/pkg/constant/s3key"
	"github.com/Hidayathamir/karcisdotcom/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/karcisdotcom/pkg/errkit"
	"github.com/Hidayathamir/karcisdotcom/pkg/pagination"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestStoryUsecaseImpl_Create_Success(t *testing.T) {
	cfg := config.NewConfig()
	storyRepository := &mock.StoryRepositoryMock{}
	s3Client := &mock.S3ClientMock{}

	u := &storyusecase.StoryUsecaseImpl{
		Cfg:             cfg,
		StoryRepository: storyRepository,
		S3Client:        s3Client,
	}

	var existsReq dto.S3ObjectExistsRequest
	s3Client.ObjectExistsFunc = func(ctx context.Context, req dto.S3ObjectExistsRequest) (dto.S3ObjectExistsResponse, error) {
		existsReq = req
		return dto.S3ObjectExistsResponse{Exists: true, Size: 1024}, nil
	}

	var created entity.Story
	storyRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, story *entity.Story) error {
		story.ID = 11
		story.CreatedAt = time.Now()
		created = *story
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})

	res, err := u.Create(ctx, dto.CreateStoryRequest{Key: "user7/123-file.png"})

	require.Nil(t, err)
	require.Equal(t, "user7/123-file.png", existsReq.Key)
	require.Equal(t, int64(7), created.UserID)
	require.Contains(t, created.ImageURL, "user7/123-file.png")
	require.WithinDuration(t, time.Now().Add(24*time.Hour), created.ExpiresAt, time.Minute)
	require.Equal(t, int64(11), res.ID)
	require.Equal(t, int64(7), res.UserID)
	require.Equal(t, created.ImageURL, res.ImageURL)
}

func TestStoryUsecaseImpl_Create_Fail_ValidateStruct(t *testing.T) {
	u := &storyusecase.StoryUsecaseImpl{}

	res, err := u.Create(context.Background(), dto.CreateStoryRequest{})

	require.Equal(t, dto.StoryResponse{}, res)
	require.NotNil(t, err)
	var verrs validator.ValidationErrors
	require.ErrorAs(t, err, &verrs)
}

func TestStoryUsecaseImpl_Create_Fail_KeyNotOwnedByCaller(t *testing.T) {
	u := &storyusecase.StoryUsecaseImpl{}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "victim"})

	_, err := u.Create(ctx, dto.CreateStoryRequest{Key: "victim2/123-file.png"})

	require.NotNil(t, err)
	require.Equal(t, http.StatusForbidden, errkit.GetHTTPError(err).HTTPCode)
}

func TestStoryUsecaseImpl_Create_Fail_ObjectMissingInStorage(t *testing.T) {
	s3Client := &mock.S3ClientMock{}
	s3Client.ObjectExistsFunc = func(ctx context.Context, req dto.S3ObjectExistsRequest) (dto.S3ObjectExistsResponse, error) {
		return dto.S3ObjectExistsResponse{Exists: false}, nil
	}

	u := &storyusecase.StoryUsecaseImpl{
		Cfg:      config.NewConfig(),
		S3Client: s3Client,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})

	_, err := u.Create(ctx, dto.CreateStoryRequest{Key: "user7/123-file.png"})

	require.NotNil(t, err)
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestStoryUsecaseImpl_Create_Fail_Repository(t *testing.T) {
	s3Client := &mock.S3ClientMock{}
	s3Client.ObjectExistsFunc = func(ctx context.Context, req dto.S3ObjectExistsRequest) (dto.S3ObjectExistsResponse, error) {
		return dto.S3ObjectExistsResponse{Exists: true, Size: 10}, nil
	}
	storyRepository := &mock.StoryRepositoryMock{}
	storyRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, story *entity.Story) error {
		return errors.New("insert failed")
	}

	u := &storyusecase.StoryUsecaseImpl{
		Cfg:             config.NewConfig(),
		StoryRepository: storyRepository,
		S3Client:        s3Client,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})

	_, err := u.Create(ctx, dto.CreateStoryRequest{Key: "user7/123-file.png"})

	require.NotNil(t, err)
}

func TestStoryUsecaseImpl_Delete_Success(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	storyRepository := &mock.StoryRepositoryMock{}
	s3Client := &mock.S3ClientMock{}
	cfg := config.NewConfig()

	u := &storyusecase.StoryUsecaseImpl{
		Cfg:             cfg,
		DB:              gormDB,
		StoryRepository: storyRepository,
		S3Client:        s3Client,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	imageURL := "http://localhost:9100/image/user/123_file.jpg"
	storyRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, story *entity.Story, id int64) error {
		require.Equal(t, int64(5), id)
		*story = entity.Story{ID: 5, UserID: 7, ImageURL: imageURL}
		return nil
	}

	var deletedID int64
	storyRepository.DeleteByIDFunc = func(ctx context.Context, db *gorm.DB, story *entity.Story) error {
		deletedID = story.ID
		return nil
	}

	var deletedKey string
	s3Client.DeleteObjectFunc = func(ctx context.Context, req dto.S3DeleteObjectRequest) (dto.S3DeleteObjectResponse, error) {
		deletedKey = req.Key
		return dto.S3DeleteObjectResponse{Deleted: true}, nil
	}

	mockDB.ExpectBegin()
	mockDB.ExpectCommit()

	err := u.Delete(ctx, dto.DeleteStoryRequest{ID: 5})

	require.Nil(t, err)
	require.Equal(t, int64(5), deletedID)
	require.Equal(t, s3key.KeyFromImageURL(cfg.GetAWSBaseEndpoint(), imageURL), deletedKey)
}

func TestStoryUsecaseImpl_Delete_Fail_ValidateStruct(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	u := &storyusecase.StoryUsecaseImpl{
		DB:              gormDB,
		StoryRepository: &mock.StoryRepositoryMock{},
	}

	err := u.Delete(context.Background(), dto.DeleteStoryRequest{ID: 0})

	require.NotNil(t, err)
}

func TestStoryUsecaseImpl_Delete_Fail_NotOwner(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	storyRepository := &mock.StoryRepositoryMock{}
	storyRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, story *entity.Story, id int64) error {
		*story = entity.Story{ID: id, UserID: 99}
		return nil
	}

	u := &storyusecase.StoryUsecaseImpl{
		DB:              gormDB,
		StoryRepository: storyRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	err := u.Delete(ctx, dto.DeleteStoryRequest{ID: 5})

	require.NotNil(t, err)
	require.Equal(t, http.StatusForbidden, errkit.GetHTTPError(err).HTTPCode)
	require.Empty(t, storyRepository.DeleteByIDCalls())
}

func TestStoryUsecaseImpl_Delete_Fail_DeleteObject(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	storyRepository := &mock.StoryRepositoryMock{}
	s3Client := &mock.S3ClientMock{}

	u := &storyusecase.StoryUsecaseImpl{
		Cfg:             config.NewConfig(),
		DB:              gormDB,
		StoryRepository: storyRepository,
		S3Client:        s3Client,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	storyRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, story *entity.Story, id int64) error {
		*story = entity.Story{ID: id, UserID: 7, ImageURL: "http://localhost:9100/image/user/123_file.jpg"}
		return nil
	}
	storyRepository.DeleteByIDFunc = func(ctx context.Context, db *gorm.DB, story *entity.Story) error {
		return nil
	}
	s3Client.DeleteObjectFunc = func(ctx context.Context, req dto.S3DeleteObjectRequest) (dto.S3DeleteObjectResponse, error) {
		return dto.S3DeleteObjectResponse{}, errors.New("s3 delete failed")
	}

	mockDB.ExpectBegin()
	mockDB.ExpectRollback()

	err := u.Delete(ctx, dto.DeleteStoryRequest{ID: 5})

	require.NotNil(t, err)
}

var errDB = errors.New("db failed")

func TestStoryUsecaseImpl_GetByUserID_Success(t *testing.T) {
	storyRepository := &mock.StoryRepositoryMock{}

	u := &storyusecase.StoryUsecaseImpl{
		StoryRepository: storyRepository,
	}

	now := time.Now()
	storyRepository.FindActiveByUserIDFunc = func(ctx context.Context, db *gorm.DB, storyList *entity.StoryList, userID int64, nowArg time.Time) error {
		require.Equal(t, int64(3), userID)
		require.WithinDuration(t, now, nowArg, time.Minute)
		*storyList = entity.StoryList{
			{ID: 2, UserID: 3, ImageURL: "url-2", ExpiresAt: now.Add(time.Hour)},
			{ID: 1, UserID: 3, ImageURL: "url-1", ExpiresAt: now.Add(time.Hour)},
		}
		return nil
	}

	res, err := u.GetByUserID(context.Background(), dto.GetUserStoriesRequest{UserID: 3})

	require.Nil(t, err)
	require.Len(t, res.Stories, 2)
	require.Equal(t, int64(2), res.Stories[0].ID)
	require.Equal(t, "url-1", res.Stories[1].ImageURL)
}

func TestStoryUsecaseImpl_GetByUserID_Fail_ValidateStruct(t *testing.T) {
	u := &storyusecase.StoryUsecaseImpl{}

	_, err := u.GetByUserID(context.Background(), dto.GetUserStoriesRequest{})

	require.NotNil(t, err)
}

func TestStoryUsecaseImpl_GetByUserID_Fail_Repository(t *testing.T) {
	storyRepository := &mock.StoryRepositoryMock{}
	storyRepository.FindActiveByUserIDFunc = func(ctx context.Context, db *gorm.DB, storyList *entity.StoryList, userID int64, now time.Time) error {
		return errDB
	}

	u := &storyusecase.StoryUsecaseImpl{
		StoryRepository: storyRepository,
	}

	_, err := u.GetByUserID(context.Background(), dto.GetUserStoriesRequest{UserID: 3})

	require.NotNil(t, err)
}

func TestStoryUsecaseImpl_GetByUserID_Success_SeenFlag(t *testing.T) {
	storyRepository := &mock.StoryRepositoryMock{}
	storyViewRepository := &mock.StoryViewRepositoryMock{}
	u := &storyusecase.StoryUsecaseImpl{
		StoryRepository:     storyRepository,
		StoryViewRepository: storyViewRepository,
	}

	now := time.Now()
	storyRepository.FindActiveByUserIDFunc = func(ctx context.Context, db *gorm.DB, storyList *entity.StoryList, userID int64, nowArg time.Time) error {
		*storyList = entity.StoryList{
			{ID: 2, UserID: 3, ImageURL: "url-2", ExpiresAt: now.Add(time.Hour)},
			{ID: 1, UserID: 3, ImageURL: "url-1", ExpiresAt: now.Add(time.Hour)},
		}
		return nil
	}
	storyViewRepository.FindSeenStoryIDsByViewerIDFunc = func(ctx context.Context, db *gorm.DB, storyIDs []int64, viewerID int64) ([]int64, error) {
		require.Equal(t, int64(7), viewerID)
		return []int64{1}, nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})
	res, err := u.GetByUserID(ctx, dto.GetUserStoriesRequest{UserID: 3})
	require.Nil(t, err)
	require.Len(t, res.Stories, 2)
	require.False(t, res.Stories[0].Seen)
	require.True(t, res.Stories[1].Seen)
}

func TestStoryUsecaseImpl_GetViewers_Success(t *testing.T) {
	storyRepository := &mock.StoryRepositoryMock{}
	storyViewRepository := &mock.StoryViewRepositoryMock{}
	u := &storyusecase.StoryUsecaseImpl{
		StoryRepository:     storyRepository,
		StoryViewRepository: storyViewRepository,
	}

	now := time.Now()
	storyRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, story *entity.Story, id int64) error {
		require.Equal(t, int64(5), id)
		*story = entity.Story{ID: 5, UserID: 7}
		return nil
	}
	storyViewRepository.FindViewersByStoryIDFunc = func(ctx context.Context, db *gorm.DB, storyViewerList *entity.StoryViewerList, storyID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		require.Equal(t, int64(5), storyID)
		require.Equal(t, 3, limit)
		require.Zero(t, cursorID)
		*storyViewerList = entity.StoryViewerList{
			{UserID: 2, Username: "two", Name: "Two", AvatarURL: "a-2", StoryViewID: 102, SeenAt: now},
			{UserID: 3, Username: "three", Name: "Three", AvatarURL: "a-3", StoryViewID: 101, SeenAt: now.Add(-time.Minute)},
			{UserID: 4, Username: "four", Name: "Four", AvatarURL: "a-4", StoryViewID: 100, SeenAt: now.Add(-2 * time.Minute)},
		}
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})
	res, err := u.GetViewers(ctx, dto.StoryViewersRequest{
		StoryID: 5,
		Page:    dto.PageRequest{Limit: 2},
	})
	require.Nil(t, err)
	require.Len(t, res.Data, 2)
	require.Equal(t, int64(2), res.Data[0].UserID)
	require.Equal(t, "two", res.Data[0].Username)
	require.Equal(t, "Two", res.Data[0].Name)
	require.Equal(t, "a-2", res.Data[0].AvatarURL)
	require.Equal(t, now, res.Data[0].SeenAt)
	require.NotEmpty(t, res.NextCursor)
	require.Equal(t, int64(101), decodeCursorID(t, res.NextCursor))
}

func TestStoryUsecaseImpl_GetViewers_Success_LastPage(t *testing.T) {
	storyRepository := &mock.StoryRepositoryMock{}
	storyViewRepository := &mock.StoryViewRepositoryMock{}
	u := &storyusecase.StoryUsecaseImpl{
		StoryRepository:     storyRepository,
		StoryViewRepository: storyViewRepository,
	}

	storyRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, story *entity.Story, id int64) error {
		*story = entity.Story{ID: 5, UserID: 7}
		return nil
	}
	storyViewRepository.FindViewersByStoryIDFunc = func(ctx context.Context, db *gorm.DB, storyViewerList *entity.StoryViewerList, storyID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		*storyViewerList = entity.StoryViewerList{
			{UserID: 2, Username: "two", StoryViewID: 100, SeenAt: time.Now()},
		}
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})
	res, err := u.GetViewers(ctx, dto.StoryViewersRequest{StoryID: 5})
	require.Nil(t, err)
	require.Len(t, res.Data, 1)
	require.Empty(t, res.NextCursor)
}

func TestStoryUsecaseImpl_GetViewers_Success_PassesCursor(t *testing.T) {
	storyRepository := &mock.StoryRepositoryMock{}
	storyViewRepository := &mock.StoryViewRepositoryMock{}
	u := &storyusecase.StoryUsecaseImpl{
		StoryRepository:     storyRepository,
		StoryViewRepository: storyViewRepository,
	}

	cursorCreatedAt := time.Now().Add(-time.Hour).UTC().Truncate(time.Microsecond)
	storyRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, story *entity.Story, id int64) error {
		*story = entity.Story{ID: 5, UserID: 7}
		return nil
	}
	storyViewRepository.FindViewersByStoryIDFunc = func(ctx context.Context, db *gorm.DB, storyViewerList *entity.StoryViewerList, storyID int64, gotCreatedAt time.Time, gotID int64, limit int) error {
		require.True(t, cursorCreatedAt.Equal(gotCreatedAt))
		require.Equal(t, int64(9), gotID)
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})
	cursor := pagination.Encode(pagination.Cursor{CreatedAt: cursorCreatedAt, ID: 9})
	_, err := u.GetViewers(ctx, dto.StoryViewersRequest{
		StoryID: 5,
		Page:    dto.PageRequest{Cursor: cursor},
	})
	require.Nil(t, err)
}

func TestStoryUsecaseImpl_GetViewers_Fail_ForbiddenNotAuthor(t *testing.T) {
	storyRepository := &mock.StoryRepositoryMock{}
	storyRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, story *entity.Story, id int64) error {
		*story = entity.Story{ID: 5, UserID: 3}
		return nil
	}
	u := &storyusecase.StoryUsecaseImpl{
		StoryRepository: storyRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})
	_, err := u.GetViewers(ctx, dto.StoryViewersRequest{StoryID: 5})
	require.NotNil(t, err)
	require.Equal(t, http.StatusForbidden, errkit.GetHTTPError(err).HTTPCode)
}

func TestStoryUsecaseImpl_GetViewers_Fail_ValidateStruct(t *testing.T) {
	u := &storyusecase.StoryUsecaseImpl{}
	_, err := u.GetViewers(context.Background(), dto.StoryViewersRequest{})
	require.NotNil(t, err)
	var verrs validator.ValidationErrors
	require.ErrorAs(t, err, &verrs)
}

func TestStoryUsecaseImpl_GetViewers_Fail_Unauthenticated(t *testing.T) {
	u := &storyusecase.StoryUsecaseImpl{}
	_, err := u.GetViewers(context.Background(), dto.StoryViewersRequest{StoryID: 5})
	require.NotNil(t, err)
	require.Equal(t, http.StatusUnauthorized, errkit.GetHTTPError(err).HTTPCode)
}

func TestStoryUsecaseImpl_GetViewers_Fail_InvalidCursor(t *testing.T) {
	u := &storyusecase.StoryUsecaseImpl{}
	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})
	_, err := u.GetViewers(ctx, dto.StoryViewersRequest{
		StoryID: 5,
		Page:    dto.PageRequest{Cursor: "not-a-cursor"},
	})
	require.NotNil(t, err)
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestStoryUsecaseImpl_GetViewers_Fail_StoryNotFound(t *testing.T) {
	storyRepository := &mock.StoryRepositoryMock{}
	storyRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, story *entity.Story, id int64) error {
		return errkit.SetCode(errors.New("not found"), http.StatusNotFound)
	}
	u := &storyusecase.StoryUsecaseImpl{
		StoryRepository: storyRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})
	_, err := u.GetViewers(ctx, dto.StoryViewersRequest{StoryID: 5})
	require.NotNil(t, err)
	require.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}

func TestStoryUsecaseImpl_GetViewers_Fail_Repository(t *testing.T) {
	storyRepository := &mock.StoryRepositoryMock{}
	storyViewRepository := &mock.StoryViewRepositoryMock{}
	u := &storyusecase.StoryUsecaseImpl{
		StoryRepository:     storyRepository,
		StoryViewRepository: storyViewRepository,
	}

	storyRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, story *entity.Story, id int64) error {
		*story = entity.Story{ID: 5, UserID: 7}
		return nil
	}
	storyViewRepository.FindViewersByStoryIDFunc = func(ctx context.Context, db *gorm.DB, storyViewerList *entity.StoryViewerList, storyID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		return errDB
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})
	_, err := u.GetViewers(ctx, dto.StoryViewersRequest{StoryID: 5})
	require.NotNil(t, err)
}

func decodeCursorID(t *testing.T, cursor string) int64 {
	t.Helper()

	decoded, ok, err := pagination.Decode(cursor)
	require.Nil(t, err)
	require.True(t, ok)
	return decoded.ID
}

func TestStoryUsecaseImpl_List_Success_GroupedByUser(t *testing.T) {
	storyRepository := &mock.StoryRepositoryMock{}
	storyViewRepository := &mock.StoryViewRepositoryMock{}
	userRepository := &mock.UserRepositoryMock{}

	u := &storyusecase.StoryUsecaseImpl{
		StoryRepository:     storyRepository,
		StoryViewRepository: storyViewRepository,
		UserRepository:      userRepository,
	}

	now := time.Now()
	storyRepository.FindActiveFeedByFollowerIDFunc = func(ctx context.Context, db *gorm.DB, storyList *entity.StoryList, followerID int64, nowArg time.Time) error {
		require.Equal(t, int64(7), followerID)
		require.WithinDuration(t, now, nowArg, time.Minute)
		*storyList = entity.StoryList{
			{ID: 3, UserID: 2, ImageURL: "url-3", ExpiresAt: now.Add(time.Hour)},
			{ID: 2, UserID: 2, ImageURL: "url-2", ExpiresAt: now.Add(time.Hour)},
			{ID: 1, UserID: 9, ImageURL: "url-1", ExpiresAt: now.Add(time.Hour)},
		}
		return nil
	}
	storyViewRepository.FindSeenStoryIDsByViewerIDFunc = func(ctx context.Context, db *gorm.DB, storyIDs []int64, viewerID int64) ([]int64, error) {
		require.Equal(t, int64(7), viewerID)
		require.ElementsMatch(t, []int64{3, 2, 1}, storyIDs)
		return []int64{3}, nil
	}

	var requestedIDs []int64
	userRepository.FindByIDsFunc = func(ctx context.Context, db *gorm.DB, userList *entity.UserList, ids []int64) error {
		requestedIDs = ids
		*userList = entity.UserList{
			{ID: 2, Username: "two"},
			{ID: 9, Username: "nine"},
		}
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})

	res, err := u.List(ctx)

	require.Nil(t, err)
	require.Equal(t, []int64{2, 9}, requestedIDs)
	require.Len(t, res.Groups, 2)

	require.Equal(t, int64(2), res.Groups[0].UserID)
	require.Equal(t, "two", res.Groups[0].Username)
	require.Len(t, res.Groups[0].Stories, 2)
	require.Equal(t, int64(3), res.Groups[0].Stories[0].ID)
	require.Equal(t, int64(2), res.Groups[0].Stories[1].ID)

	require.Equal(t, int64(9), res.Groups[1].UserID)
	require.Equal(t, "nine", res.Groups[1].Username)
	require.Len(t, res.Groups[1].Stories, 1)

	require.True(t, res.Groups[0].Stories[0].Seen)
	require.False(t, res.Groups[0].Stories[1].Seen)
	require.False(t, res.Groups[1].Stories[0].Seen)
}

func TestStoryUsecaseImpl_List_Success_NoStories(t *testing.T) {
	storyRepository := &mock.StoryRepositoryMock{}
	storyRepository.FindActiveFeedByFollowerIDFunc = func(ctx context.Context, db *gorm.DB, storyList *entity.StoryList, followerID int64, now time.Time) error {
		return nil
	}

	u := &storyusecase.StoryUsecaseImpl{
		StoryRepository: storyRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})

	res, err := u.List(ctx)

	require.Nil(t, err)
	require.NotNil(t, res.Groups)
	require.Empty(t, res.Groups)
}

func TestStoryUsecaseImpl_List_Fail_Repository(t *testing.T) {
	storyRepository := &mock.StoryRepositoryMock{}
	storyRepository.FindActiveFeedByFollowerIDFunc = func(ctx context.Context, db *gorm.DB, storyList *entity.StoryList, followerID int64, now time.Time) error {
		return errDB
	}

	u := &storyusecase.StoryUsecaseImpl{
		StoryRepository: storyRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})

	_, err := u.List(ctx)

	require.NotNil(t, err)
}

func TestStoryUsecaseImpl_MarkSeen_Success(t *testing.T) {
	storyRepository := &mock.StoryRepositoryMock{}
	storyViewRepository := &mock.StoryViewRepositoryMock{}
	u := &storyusecase.StoryUsecaseImpl{
		StoryRepository:     storyRepository,
		StoryViewRepository: storyViewRepository,
	}

	storyRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, story *entity.Story, id int64) error {
		require.Equal(t, int64(5), id)
		*story = entity.Story{ID: 5, UserID: 3, ExpiresAt: time.Now().Add(time.Hour)}
		return nil
	}
	var created entity.StoryView
	storyViewRepository.CreateIfAbsentFunc = func(ctx context.Context, db *gorm.DB, storyView *entity.StoryView) (bool, error) {
		created = *storyView
		return true, nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})
	err := u.MarkSeen(ctx, dto.MarkStorySeenRequest{ID: 5})
	require.Nil(t, err)
	require.Equal(t, int64(5), created.StoryID)
	require.Equal(t, int64(7), created.ViewerUserID)
}

func TestStoryUsecaseImpl_MarkSeen_Success_Idempotent(t *testing.T) {
	storyRepository := &mock.StoryRepositoryMock{}
	storyViewRepository := &mock.StoryViewRepositoryMock{}
	u := &storyusecase.StoryUsecaseImpl{
		StoryRepository:     storyRepository,
		StoryViewRepository: storyViewRepository,
	}

	storyRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, story *entity.Story, id int64) error {
		*story = entity.Story{ID: 5, UserID: 3, ExpiresAt: time.Now().Add(time.Hour)}
		return nil
	}
	// A duplicate view inserts nothing but is not an error.
	storyViewRepository.CreateIfAbsentFunc = func(ctx context.Context, db *gorm.DB, storyView *entity.StoryView) (bool, error) {
		return false, nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})
	require.Nil(t, u.MarkSeen(ctx, dto.MarkStorySeenRequest{ID: 5}))
}

func TestStoryUsecaseImpl_MarkSeen_Success_AuthorNoOp(t *testing.T) {
	storyRepository := &mock.StoryRepositoryMock{}
	storyViewRepository := &mock.StoryViewRepositoryMock{}
	u := &storyusecase.StoryUsecaseImpl{
		StoryRepository:     storyRepository,
		StoryViewRepository: storyViewRepository,
	}

	storyRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, story *entity.Story, id int64) error {
		*story = entity.Story{ID: 5, UserID: 7, ExpiresAt: time.Now().Add(time.Hour)}
		return nil
	}
	storyViewRepository.CreateIfAbsentFunc = func(ctx context.Context, db *gorm.DB, storyView *entity.StoryView) (bool, error) {
		t.Fatal("the author must not be recorded as a viewer")
		return false, nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})
	require.Nil(t, u.MarkSeen(ctx, dto.MarkStorySeenRequest{ID: 5}))
}

func TestStoryUsecaseImpl_MarkSeen_Fail_ValidateStruct(t *testing.T) {
	u := &storyusecase.StoryUsecaseImpl{}
	err := u.MarkSeen(context.Background(), dto.MarkStorySeenRequest{})
	require.NotNil(t, err)
	var verrs validator.ValidationErrors
	require.ErrorAs(t, err, &verrs)
}

func TestStoryUsecaseImpl_MarkSeen_Fail_Unauthenticated(t *testing.T) {
	u := &storyusecase.StoryUsecaseImpl{}
	err := u.MarkSeen(context.Background(), dto.MarkStorySeenRequest{ID: 5})
	require.NotNil(t, err)
	require.Equal(t, http.StatusUnauthorized, errkit.GetHTTPError(err).HTTPCode)
}

func TestStoryUsecaseImpl_MarkSeen_Fail_StoryNotFound(t *testing.T) {
	storyRepository := &mock.StoryRepositoryMock{}
	storyRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, story *entity.Story, id int64) error {
		return errkit.SetCode(errors.New("not found"), http.StatusNotFound)
	}
	u := &storyusecase.StoryUsecaseImpl{
		StoryRepository: storyRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})
	err := u.MarkSeen(ctx, dto.MarkStorySeenRequest{ID: 5})
	require.NotNil(t, err)
	require.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}

func TestStoryUsecaseImpl_MarkSeen_Fail_ExpiredStory(t *testing.T) {
	storyRepository := &mock.StoryRepositoryMock{}
	storyRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, story *entity.Story, id int64) error {
		*story = entity.Story{ID: 5, UserID: 3, ExpiresAt: time.Now().Add(-time.Minute)}
		return nil
	}
	u := &storyusecase.StoryUsecaseImpl{
		StoryRepository: storyRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})
	err := u.MarkSeen(ctx, dto.MarkStorySeenRequest{ID: 5})
	require.NotNil(t, err)
	require.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}

func TestStoryUsecaseImpl_MarkSeen_Fail_Repository(t *testing.T) {
	storyRepository := &mock.StoryRepositoryMock{}
	storyViewRepository := &mock.StoryViewRepositoryMock{}
	u := &storyusecase.StoryUsecaseImpl{
		StoryRepository:     storyRepository,
		StoryViewRepository: storyViewRepository,
	}

	storyRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, story *entity.Story, id int64) error {
		*story = entity.Story{ID: 5, UserID: 3, ExpiresAt: time.Now().Add(time.Hour)}
		return nil
	}
	storyViewRepository.CreateIfAbsentFunc = func(ctx context.Context, db *gorm.DB, storyView *entity.StoryView) (bool, error) {
		return false, errDB
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})
	require.NotNil(t, u.MarkSeen(ctx, dto.MarkStorySeenRequest{ID: 5}))
}
