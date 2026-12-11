package imageusecase_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Hidayathamir/karcisdotcom/internal/config"
	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/internal/mock"
	"github.com/Hidayathamir/karcisdotcom/internal/outbound/repository"
	"github.com/Hidayathamir/karcisdotcom/internal/usecase/imageusecase"
	"github.com/Hidayathamir/karcisdotcom/pkg/constant/bucketname"
	"github.com/Hidayathamir/karcisdotcom/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/karcisdotcom/pkg/errkit"
	"github.com/Hidayathamir/karcisdotcom/pkg/pagination"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestImageUsecaseImpl_BatchUpdateImageLikeCount_Success(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}
	likeRepository := &mock.LikeRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:              gormDB,
		ImageRepository: imageRepository,
		LikeRepository:  likeRepository,
	}

	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		require.Equal(t, int64(100), id)
		// Stored counter drifted to 1 while three active like rows exist.
		image.ID = id
		image.LikeCount = 1
		return nil
	}

	likeRepository.FindByImageIDFunc = func(ctx context.Context, db *gorm.DB, likeList *entity.LikeList, imageID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		require.Equal(t, int64(100), imageID)
		*likeList = entity.LikeList{{ID: 1}, {ID: 2}, {ID: 3}}
		return nil
	}

	incremented := 0
	imageRepository.IncrementLikeCountByIDFunc = func(ctx context.Context, db *gorm.DB, id int64, count int) error {
		incremented++
		require.Equal(t, int64(100), id)
		require.Equal(t, 2, count)
		return nil
	}

	err := u.BatchUpdateImageLikeCount(context.Background(), dto.BatchUpdateImageLikeCountRequest{
		ImageIncreaseLikeCountList: dto.ImageIncreaseLikeCountList{{ImageID: 100, Count: 10}},
	})

	require.Nil(t, err)
	require.Equal(t, 1, incremented)
}

func TestImageUsecaseImpl_BatchUpdateImageLikeCount_Success_AlreadyInSync(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}
	likeRepository := &mock.LikeRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:              gormDB,
		ImageRepository: imageRepository,
		LikeRepository:  likeRepository,
	}

	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		image.LikeCount = 2
		return nil
	}

	likeRepository.FindByImageIDFunc = func(ctx context.Context, db *gorm.DB, likeList *entity.LikeList, imageID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		*likeList = entity.LikeList{{ID: 1}, {ID: 2}}
		return nil
	}

	// Replaying an event for an already-correct counter must not touch the row.
	imageRepository.IncrementLikeCountByIDFunc = func(ctx context.Context, db *gorm.DB, id int64, count int) error {
		t.Fatal("like count should not be incremented when already in sync")
		return nil
	}

	err := u.BatchUpdateImageLikeCount(context.Background(), dto.BatchUpdateImageLikeCountRequest{
		ImageIncreaseLikeCountList: dto.ImageIncreaseLikeCountList{{ImageID: 100, Count: 1}},
	})

	require.Nil(t, err)
}

func TestImageUsecaseImpl_BatchUpdateImageLikeCount_Success_ImageNotFound(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:              gormDB,
		ImageRepository: imageRepository,
		LikeRepository:  &mock.LikeRepositoryMock{},
	}

	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		err := errors.New("image not found")
		return errkit.AddFuncName(errkit.SetCode(err, http.StatusNotFound), "imageusecase_test.TestImageUsecaseImpl_BatchUpdateImageLikeCount_Success_ImageNotFound")
	}

	err := u.BatchUpdateImageLikeCount(context.Background(), dto.BatchUpdateImageLikeCountRequest{
		ImageIncreaseLikeCountList: dto.ImageIncreaseLikeCountList{{ImageID: 100, Count: -1}},
	})

	require.Nil(t, err)
}

func TestImageUsecaseImpl_BatchUpdateImageLikeCount_Fail_FindByID(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:              gormDB,
		ImageRepository: imageRepository,
		LikeRepository:  &mock.LikeRepositoryMock{},
	}

	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		return assert.AnError
	}

	err := u.BatchUpdateImageLikeCount(context.Background(), dto.BatchUpdateImageLikeCountRequest{
		ImageIncreaseLikeCountList: dto.ImageIncreaseLikeCountList{{ImageID: 100, Count: 1}},
	})

	require.ErrorIs(t, err, assert.AnError)
}

func TestImageUsecaseImpl_BatchUpdateImageLikeCount_Fail_FindByImageID(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}
	likeRepository := &mock.LikeRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:              gormDB,
		ImageRepository: imageRepository,
		LikeRepository:  likeRepository,
	}

	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		return nil
	}

	likeRepository.FindByImageIDFunc = func(ctx context.Context, db *gorm.DB, likeList *entity.LikeList, imageID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		return assert.AnError
	}

	err := u.BatchUpdateImageLikeCount(context.Background(), dto.BatchUpdateImageLikeCountRequest{
		ImageIncreaseLikeCountList: dto.ImageIncreaseLikeCountList{{ImageID: 100, Count: 1}},
	})

	require.ErrorIs(t, err, assert.AnError)
}

func TestImageUsecaseImpl_CleanupDeletedImageStorage_Success(t *testing.T) {
	cfg := config.NewConfig()
	s3Client := &mock.S3ClientMock{}

	u := &imageusecase.ImageUsecaseImpl{
		Cfg:      cfg,
		S3Client: s3Client,
	}

	url := cfg.GetAWSBaseEndpoint() + "/" + bucketname.Image + "/user/123_file.jpg"

	var got dto.S3DeleteObjectRequest
	s3Client.DeleteObjectFunc = func(ctx context.Context, req dto.S3DeleteObjectRequest) (dto.S3DeleteObjectResponse, error) {
		got = req
		return dto.S3DeleteObjectResponse{Deleted: true}, nil
	}

	err := u.CleanupDeletedImageStorage(context.Background(), dto.CleanupDeletedImageStorageRequest{ID: 5, URL: url})

	require.Nil(t, err)
	require.Equal(t, bucketname.Image, got.Bucket)
	require.Equal(t, "user/123_file.jpg", got.Key)
}

func TestImageUsecaseImpl_CleanupDeletedImageStorage_Fail_DeleteObject(t *testing.T) {
	cfg := config.NewConfig()
	s3Client := &mock.S3ClientMock{}

	u := &imageusecase.ImageUsecaseImpl{
		Cfg:      cfg,
		S3Client: s3Client,
	}

	s3Client.DeleteObjectFunc = func(ctx context.Context, req dto.S3DeleteObjectRequest) (dto.S3DeleteObjectResponse, error) {
		return dto.S3DeleteObjectResponse{}, errDeleteS3
	}

	err := u.CleanupDeletedImageStorage(context.Background(), dto.CleanupDeletedImageStorageRequest{ID: 5, URL: "http://x/image/k.jpg"})

	require.ErrorIs(t, err, errDeleteS3)
}

var errCommentNotFound = errors.New("record not found")

func newCommentLikeUsecase(t *testing.T) (*imageusecase.ImageUsecaseImpl, *mock.CommentRepositoryMock, *mock.CommentLikeRepositoryMock, sqlmock.Sqlmock) {
	t.Helper()
	gormDB, mockDB := newFakeDB(t)
	commentRepository := &mock.CommentRepositoryMock{}
	commentLikeRepository := &mock.CommentLikeRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                    gormDB,
		CommentRepository:     commentRepository,
		CommentLikeRepository: commentLikeRepository,
	}

	commentLikeRepository.CountByCommentIDsFunc = func(ctx context.Context, db *gorm.DB, commentIDs []int64) (map[int64]int64, error) {
		return map[int64]int64{}, nil
	}

	return u, commentRepository, commentLikeRepository, mockDB
}

func ctxWithUser() context.Context {
	return ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})
}

func TestImageUsecaseImpl_LikeComment_Success(t *testing.T) {
	u, commentRepository, commentLikeRepository, mockDB := newCommentLikeUsecase(t)

	commentRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, comment *entity.Comment, id int64) error {
		assert.Equal(t, int64(11), id)
		*comment = entity.Comment{ID: id, ImageID: 100}
		return nil
	}

	created := []entity.CommentLike{}
	commentLikeRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, commentLike *entity.CommentLike) error {
		created = append(created, *commentLike)
		return nil
	}
	commentLikeRepository.CountByCommentIDsFunc = func(ctx context.Context, db *gorm.DB, commentIDs []int64) (map[int64]int64, error) {
		return map[int64]int64{11: 3}, nil
	}

	mockDB.ExpectBegin()
	mockDB.ExpectCommit()

	res, err := u.LikeComment(ctxWithUser(), dto.LikeCommentRequest{ImageID: 100, CommentID: 11})

	require.NoError(t, err)
	require.Equal(t, dto.CommentLikeResponse{LikeCount: 3, Liked: true}, res)
	require.Len(t, created, 1)
	require.Equal(t, int64(7), created[0].UserID)
	require.Equal(t, int64(11), created[0].CommentID)
	require.NoError(t, mockDB.ExpectationsWereMet())
}

func TestImageUsecaseImpl_LikeComment_CommentNotFound(t *testing.T) {
	u, commentRepository, commentLikeRepository, mockDB := newCommentLikeUsecase(t)

	commentRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, comment *entity.Comment, id int64) error {
		return errCommentNotFound
	}

	called := false
	commentLikeRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, commentLike *entity.CommentLike) error {
		called = true
		return nil
	}

	mockDB.ExpectBegin()
	mockDB.ExpectRollback()

	_, err := u.LikeComment(ctxWithUser(), dto.LikeCommentRequest{ImageID: 100, CommentID: 11})

	require.Error(t, err)
	require.False(t, called)
}

func TestImageUsecaseImpl_LikeComment_CommentBelongsToAnotherImage(t *testing.T) {
	u, commentRepository, commentLikeRepository, mockDB := newCommentLikeUsecase(t)

	commentRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, comment *entity.Comment, id int64) error {
		*comment = entity.Comment{ID: id, ImageID: 999}
		return nil
	}

	called := false
	commentLikeRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, commentLike *entity.CommentLike) error {
		called = true
		return nil
	}

	mockDB.ExpectBegin()
	mockDB.ExpectRollback()

	_, err := u.LikeComment(ctxWithUser(), dto.LikeCommentRequest{ImageID: 100, CommentID: 11})

	require.Error(t, err)
	require.False(t, called)
}

func TestImageUsecaseImpl_UnlikeComment_Success_NoopWhenNotLiked(t *testing.T) {
	u, commentRepository, commentLikeRepository, mockDB := newCommentLikeUsecase(t)

	commentRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, comment *entity.Comment, id int64) error {
		*comment = entity.Comment{ID: id, ImageID: 100}
		return nil
	}

	deletedCalled := false
	commentLikeRepository.DeleteByUserIDAndCommentIDFunc = func(ctx context.Context, db *gorm.DB, userID int64, commentID int64) (int64, error) {
		deletedCalled = true
		assert.Equal(t, int64(7), userID)
		assert.Equal(t, int64(11), commentID)
		return 0, nil
	}

	mockDB.ExpectBegin()
	mockDB.ExpectCommit()

	res, err := u.UnlikeComment(ctxWithUser(), dto.UnlikeCommentRequest{ImageID: 100, CommentID: 11})

	require.NoError(t, err)
	require.Equal(t, dto.CommentLikeResponse{LikeCount: 0, Liked: false}, res)
	require.True(t, deletedCalled)
	require.NoError(t, mockDB.ExpectationsWereMet())
}

func TestImageUsecaseImpl_UnlikeComment_CommentNotFound(t *testing.T) {
	u, commentRepository, _, mockDB := newCommentLikeUsecase(t)

	commentRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, comment *entity.Comment, id int64) error {
		return errCommentNotFound
	}

	mockDB.ExpectBegin()
	mockDB.ExpectRollback()

	_, err := u.UnlikeComment(ctxWithUser(), dto.UnlikeCommentRequest{ImageID: 100, CommentID: 11})

	require.Error(t, err)
}

func TestImageUsecaseImpl_GetComment_LikeCountAndLiked(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	commentRepository := &mock.CommentRepositoryMock{}
	commentLikeRepository := &mock.CommentLikeRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                    gormDB,
		CommentRepository:     commentRepository,
		CommentLikeRepository: commentLikeRepository,
	}

	parentID := int64(30)
	commentRepository.FindTopLevelByImageIDFunc = func(ctx context.Context, db *gorm.DB, commentList *entity.CommentList, imageID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		*commentList = entity.CommentList{{ID: 30, ImageID: 100}}
		return nil
	}
	commentRepository.FindRepliesByParentIDsFunc = func(ctx context.Context, db *gorm.DB, commentList *entity.CommentList, parentIDs []int64) error {
		*commentList = entity.CommentList{{ID: 41, ImageID: 100, ParentCommentID: &parentID}}
		return nil
	}

	commentLikeRepository.CountByCommentIDsFunc = func(ctx context.Context, db *gorm.DB, commentIDs []int64) (map[int64]int64, error) {
		assert.ElementsMatch(t, []int64{30, 41}, commentIDs)
		return map[int64]int64{30: 5, 41: 2}, nil
	}
	commentLikeRepository.FindLikedCommentIDsFunc = func(ctx context.Context, db *gorm.DB, userID int64, commentIDs []int64) (map[int64]struct{}, error) {
		assert.Equal(t, int64(7), userID)
		return map[int64]struct{}{41: {}}, nil
	}

	res, err := u.GetComment(ctxWithUser(), dto.GetCommentRequest{ImageID: 100})

	require.NoError(t, err)
	require.Len(t, res.Data, 1)
	require.Equal(t, 5, res.Data[0].LikeCount)
	require.False(t, res.Data[0].Liked)
	require.Len(t, res.Data[0].Replies, 1)
	require.Equal(t, 2, res.Data[0].Replies[0].LikeCount)
	require.True(t, res.Data[0].Replies[0].Liked)
}

func TestImageUsecaseImpl_Comment_Success(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	CommentRepository := &mock.CommentRepositoryMock{}
	ImageProducer := &mock.ImageProducerMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                gormDB,
		CommentRepository: CommentRepository,
		ImageProducer:     ImageProducer,
	}

	req := &dto.CommentImageRequest{
		ImageID: 100,
		Comment: "nice pic",
	}

	CommentRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.Comment) error {
		return nil
	}

	ImageProducer.SendImageCommentedFunc = func(ctx context.Context, db *gorm.DB, event *dto.ImageCommentedEvent) error {
		return nil
	}
	ImageProducer.SendMentionSyncFunc = func(ctx context.Context, db *gorm.DB, event *dto.MentionSyncEvent) error {
		return nil
	}

	ctx := context.Background()
	ctx = ctxuserauth.Set(ctx, &dto.UserAuth{ID: 1})

	mockDB.ExpectBegin()
	mockDB.ExpectCommit()

	err := u.Comment(ctx, *req)

	require.Nil(t, err)
}

func TestImageUsecaseImpl_Comment_Success_Reply(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	CommentRepository := &mock.CommentRepositoryMock{}
	ImageProducer := &mock.ImageProducerMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                gormDB,
		CommentRepository: CommentRepository,
		ImageProducer:     ImageProducer,
	}

	parentID := int64(7)
	req := &dto.CommentImageRequest{
		ImageID:         100,
		Comment:         "a reply",
		ParentCommentID: &parentID,
	}

	CommentRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, comment *entity.Comment, id int64) error {
		require.Equal(t, int64(7), id)
		*comment = entity.Comment{ID: 7, ImageID: 100}
		return nil
	}
	var created *entity.Comment
	CommentRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.Comment) error {
		created = entityMoqParam
		return nil
	}
	ImageProducer.SendImageCommentedFunc = func(ctx context.Context, db *gorm.DB, event *dto.ImageCommentedEvent) error {
		return nil
	}
	ImageProducer.SendMentionSyncFunc = func(ctx context.Context, db *gorm.DB, event *dto.MentionSyncEvent) error {
		return nil
	}

	ctx := context.Background()
	ctx = ctxuserauth.Set(ctx, &dto.UserAuth{ID: 1})

	mockDB.ExpectBegin()
	mockDB.ExpectCommit()

	err := u.Comment(ctx, *req)

	require.Nil(t, err)
	require.NotNil(t, created)
	require.NotNil(t, created.ParentCommentID)
	require.Equal(t, int64(7), *created.ParentCommentID)
}

func TestImageUsecaseImpl_Comment_Fail_ParentNotTopLevel(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	CommentRepository := &mock.CommentRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                gormDB,
		CommentRepository: CommentRepository,
	}

	grandParentID := int64(3)
	parentID := int64(7)
	req := &dto.CommentImageRequest{
		ImageID:         100,
		Comment:         "nested reply",
		ParentCommentID: &parentID,
	}

	CommentRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, comment *entity.Comment, id int64) error {
		*comment = entity.Comment{ID: 7, ImageID: 100, ParentCommentID: &grandParentID}
		return nil
	}

	ctx := context.Background()
	ctx = ctxuserauth.Set(ctx, &dto.UserAuth{ID: 1})

	mockDB.ExpectBegin()
	mockDB.ExpectRollback()

	err := u.Comment(ctx, *req)

	require.NotNil(t, err)
	require.Equal(t, 400, errkit.GetHTTPError(err).HTTPCode)
}

func TestImageUsecaseImpl_Comment_Fail_ParentDifferentImage(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	CommentRepository := &mock.CommentRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                gormDB,
		CommentRepository: CommentRepository,
	}

	parentID := int64(7)
	req := &dto.CommentImageRequest{
		ImageID:         100,
		Comment:         "reply elsewhere",
		ParentCommentID: &parentID,
	}

	CommentRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, comment *entity.Comment, id int64) error {
		*comment = entity.Comment{ID: 7, ImageID: 999}
		return nil
	}

	ctx := context.Background()
	ctx = ctxuserauth.Set(ctx, &dto.UserAuth{ID: 1})

	mockDB.ExpectBegin()
	mockDB.ExpectRollback()

	err := u.Comment(ctx, *req)

	require.NotNil(t, err)
	require.Equal(t, 404, errkit.GetHTTPError(err).HTTPCode)
}

func TestImageUsecaseImpl_Comment_Fail_ParentNotFound(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	CommentRepository := &mock.CommentRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                gormDB,
		CommentRepository: CommentRepository,
	}

	parentID := int64(7)
	req := &dto.CommentImageRequest{
		ImageID:         100,
		Comment:         "reply to missing",
		ParentCommentID: &parentID,
	}

	CommentRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, comment *entity.Comment, id int64) error {
		return assert.AnError
	}

	ctx := context.Background()
	ctx = ctxuserauth.Set(ctx, &dto.UserAuth{ID: 1})

	mockDB.ExpectBegin()
	mockDB.ExpectRollback()

	err := u.Comment(ctx, *req)

	require.ErrorIs(t, err, assert.AnError)
}

func TestImageUsecaseImpl_Comment_Fail_ValidateStruct(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	u := &imageusecase.ImageUsecaseImpl{
		DB: gormDB,
	}

	req := &dto.CommentImageRequest{} // invalid

	err := u.Comment(context.Background(), *req)

	require.NotNil(t, err)
	var verrs validator.ValidationErrors
	require.ErrorAs(t, err, &verrs)
}

func TestImageUsecaseImpl_Comment_Fail_Create(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	CommentRepository := &mock.CommentRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                gormDB,
		CommentRepository: CommentRepository,
	}

	req := &dto.CommentImageRequest{
		ImageID: 100,
		Comment: "nice pic",
	}

	CommentRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.Comment) error {
		return assert.AnError
	}

	ctx := context.Background()
	ctx = ctxuserauth.Set(ctx, &dto.UserAuth{ID: 1})

	mockDB.ExpectBegin()
	mockDB.ExpectRollback()

	err := u.Comment(ctx, *req)

	require.NotNil(t, err)
	require.ErrorIs(t, err, assert.AnError)
}

func TestImageUsecaseImpl_Comment_Fail_Send(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	CommentRepository := &mock.CommentRepositoryMock{}
	ImageProducer := &mock.ImageProducerMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                gormDB,
		CommentRepository: CommentRepository,
		ImageProducer:     ImageProducer,
	}

	req := &dto.CommentImageRequest{
		ImageID: 100,
		Comment: "nice pic",
	}

	CommentRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.Comment) error {
		return nil
	}

	ImageProducer.SendImageCommentedFunc = func(ctx context.Context, db *gorm.DB, event *dto.ImageCommentedEvent) error {
		return assert.AnError
	}

	ctx := context.Background()
	ctx = ctxuserauth.Set(ctx, &dto.UserAuth{ID: 1})

	mockDB.ExpectBegin()
	mockDB.ExpectRollback()

	err := u.Comment(ctx, *req)

	require.NotNil(t, err)
	require.ErrorIs(t, err, assert.AnError)
}

func newDeleteImageCommentUsecase(t *testing.T) (*imageusecase.ImageUsecaseImpl, *mock.CommentRepositoryMock, *mock.ImageRepositoryMock, *mock.ImageProducerMock, sqlmock.Sqlmock) {
	t.Helper()
	gormDB, sqlMockDB := newFakeDB(t)
	commentRepository := &mock.CommentRepositoryMock{}
	imageRepository := &mock.ImageRepositoryMock{}
	imageProducer := &mock.ImageProducerMock{}
	imageProducer.SendMentionSyncFunc = func(ctx context.Context, db *gorm.DB, event *dto.MentionSyncEvent) error {
		return nil
	}
	u := &imageusecase.ImageUsecaseImpl{
		DB:                gormDB,
		CommentRepository: commentRepository,
		ImageRepository:   imageRepository,
		ImageProducer:     imageProducer,
	}
	commentRepository.FindRepliesByParentIDsFunc = func(ctx context.Context, db *gorm.DB, commentList *entity.CommentList, parentIDs []int64) error {
		return nil
	}
	return u, commentRepository, imageRepository, imageProducer, sqlMockDB
}

func TestImageUsecaseImpl_DeleteImageComment_Success_CommentOwner(t *testing.T) {
	u, commentRepository, imageRepository, imageProducer, sqlMockDB := newDeleteImageCommentUsecase(t)

	commentRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, comment *entity.Comment, id int64) error {
		*comment = entity.Comment{ID: 50, UserID: 1, ImageID: 100}
		return nil
	}
	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		*image = entity.Image{ID: 100, UserID: 2}
		return nil
	}
	var deleted bool
	commentRepository.DeleteByIDFunc = func(ctx context.Context, db *gorm.DB, comment *entity.Comment) error {
		deleted = true
		return nil
	}
	var deletedRepliesOf int64
	commentRepository.DeleteRepliesByParentIDFunc = func(ctx context.Context, db *gorm.DB, parentCommentID int64) (int64, error) {
		deletedRepliesOf = parentCommentID
		return 2, nil
	}
	var sentEvent *dto.ImageCommentedEvent
	imageProducer.SendImageCommentedFunc = func(ctx context.Context, db *gorm.DB, event *dto.ImageCommentedEvent) error {
		sentEvent = event
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1})

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectCommit()

	err := u.DeleteImageComment(ctx, dto.DeleteImageCommentRequest{ImageID: 100, CommentID: 50})

	require.Nil(t, err)
	require.True(t, deleted)
	require.Equal(t, int64(50), deletedRepliesOf)
	require.NotNil(t, sentEvent)
	require.Equal(t, -3, sentEvent.Count)
}

func TestImageUsecaseImpl_DeleteImageComment_Success_ReplyOnly(t *testing.T) {
	u, commentRepository, imageRepository, imageProducer, sqlMockDB := newDeleteImageCommentUsecase(t)

	parentID := int64(50)
	commentRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, comment *entity.Comment, id int64) error {
		*comment = entity.Comment{ID: 60, UserID: 1, ImageID: 100, ParentCommentID: &parentID}
		return nil
	}
	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		*image = entity.Image{ID: 100, UserID: 2}
		return nil
	}
	var deletedID int64
	commentRepository.DeleteByIDFunc = func(ctx context.Context, db *gorm.DB, comment *entity.Comment) error {
		deletedID = comment.ID
		return nil
	}
	var deleteRepliesCalled bool
	commentRepository.DeleteRepliesByParentIDFunc = func(ctx context.Context, db *gorm.DB, parentCommentID int64) (int64, error) {
		deleteRepliesCalled = true
		return 0, nil
	}
	var sentEvent *dto.ImageCommentedEvent
	imageProducer.SendImageCommentedFunc = func(ctx context.Context, db *gorm.DB, event *dto.ImageCommentedEvent) error {
		sentEvent = event
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1})

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectCommit()

	err := u.DeleteImageComment(ctx, dto.DeleteImageCommentRequest{ImageID: 100, CommentID: 60})

	require.Nil(t, err)
	require.Equal(t, int64(60), deletedID)
	require.False(t, deleteRepliesCalled)
	require.Equal(t, -1, sentEvent.Count)
}

func TestImageUsecaseImpl_DeleteImageComment_Success_ImageOwner(t *testing.T) {
	u, commentRepository, imageRepository, imageProducer, sqlMockDB := newDeleteImageCommentUsecase(t)

	commentRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, comment *entity.Comment, id int64) error {
		*comment = entity.Comment{ID: 50, UserID: 1, ImageID: 100}
		return nil
	}
	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		*image = entity.Image{ID: 100, UserID: 9}
		return nil
	}
	commentRepository.DeleteByIDFunc = func(ctx context.Context, db *gorm.DB, comment *entity.Comment) error {
		return nil
	}
	commentRepository.DeleteRepliesByParentIDFunc = func(ctx context.Context, db *gorm.DB, parentCommentID int64) (int64, error) {
		return 0, nil
	}
	imageProducer.SendImageCommentedFunc = func(ctx context.Context, db *gorm.DB, event *dto.ImageCommentedEvent) error {
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 9})

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectCommit()

	err := u.DeleteImageComment(ctx, dto.DeleteImageCommentRequest{ImageID: 100, CommentID: 50})

	require.Nil(t, err)
}

func TestImageUsecaseImpl_DeleteImageComment_Fail_ValidateStruct(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	u := &imageusecase.ImageUsecaseImpl{DB: gormDB}

	err := u.DeleteImageComment(context.Background(), dto.DeleteImageCommentRequest{})

	require.NotNil(t, err)
}

func TestImageUsecaseImpl_DeleteImageComment_Fail_CommentNotOnImage(t *testing.T) {
	u, commentRepository, _, _, _ := newDeleteImageCommentUsecase(t)

	commentRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, comment *entity.Comment, id int64) error {
		*comment = entity.Comment{ID: 50, UserID: 1, ImageID: 999}
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1})

	err := u.DeleteImageComment(ctx, dto.DeleteImageCommentRequest{ImageID: 100, CommentID: 50})

	require.NotNil(t, err)
	require.Equal(t, 404, errkit.GetHTTPError(err).HTTPCode)
}

func TestImageUsecaseImpl_DeleteImageComment_Fail_Forbidden(t *testing.T) {
	u, commentRepository, imageRepository, _, _ := newDeleteImageCommentUsecase(t)

	commentRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, comment *entity.Comment, id int64) error {
		*comment = entity.Comment{ID: 50, UserID: 1, ImageID: 100}
		return nil
	}
	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		*image = entity.Image{ID: 100, UserID: 2}
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	err := u.DeleteImageComment(ctx, dto.DeleteImageCommentRequest{ImageID: 100, CommentID: 50})

	require.NotNil(t, err)
	require.Equal(t, 403, errkit.GetHTTPError(err).HTTPCode)
}

func TestImageUsecaseImpl_DeleteImageComment_Fail_FindComment(t *testing.T) {
	u, commentRepository, _, _, _ := newDeleteImageCommentUsecase(t)

	commentRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, comment *entity.Comment, id int64) error {
		return assert.AnError
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1})

	err := u.DeleteImageComment(ctx, dto.DeleteImageCommentRequest{ImageID: 100, CommentID: 50})

	require.ErrorIs(t, err, assert.AnError)
}

func TestImageUsecaseImpl_DeleteImage_Success(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}
	imageTagRepository := &mock.ImageTagRepositoryMock{}
	imageProducer := &mock.ImageProducerMock{}
	imageSearch := &imageSearchFake{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                 gormDB,
		ImageRepository:    imageRepository,
		ImageTagRepository: imageTagRepository,
		ImageProducer:      imageProducer,
		ImageSearch:        imageSearch,
		NotifUsecase: &mock.NotifUsecaseMock{
			SyncTagsFunc: func(ctx context.Context, req dto.SyncNotificationTagsRequest) error {
				require.Equal(t, int64(5), req.ImageID)
				require.Empty(t, req.UserIDs)
				return nil
			},
		},
		HashtagUsecase: &mock.HashtagUsecaseMock{
			RemoveImageHashtagsFunc: func(ctx context.Context, db *gorm.DB, req dto.RemoveImageHashtagsRequest) error {
				require.Equal(t, int64(5), req.ImageID)
				return nil
			},
		},
	}

	imageTagRepository.DeleteByImageIDFunc = func(ctx context.Context, db *gorm.DB, imageID int64) error {
		require.Equal(t, int64(5), imageID)
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		require.Equal(t, int64(5), id)
		*image = entity.Image{ID: 5, UserID: 7, URL: "http://localhost:9100/image/user/123_file.jpg"}
		return nil
	}
	var deletedID int64
	imageRepository.DeleteByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image) error {
		deletedID = image.ID
		return nil
	}
	var producedURL string
	imageProducer.SendImageDeletedFunc = func(ctx context.Context, db *gorm.DB, event *dto.ImageDeletedEvent) error {
		producedURL = event.URL
		return nil
	}
	imageProducer.SendMentionSyncFunc = func(ctx context.Context, db *gorm.DB, event *dto.MentionSyncEvent) error {
		return nil
	}

	mockDB.ExpectBegin()
	mockDB.ExpectCommit()

	err := u.DeleteImage(ctx, dto.DeleteImageRequest{ID: 5})

	require.Nil(t, err)
	require.Equal(t, int64(5), deletedID)
	require.Equal(t, "http://localhost:9100/image/user/123_file.jpg", producedURL)
	require.Equal(t, []int64{5}, imageSearch.deletedIDs)
	require.Len(t, imageProducer.SendImageDeletedCalls(), 1)
}

func TestImageUsecaseImpl_DeleteImage_Fail_ValidateStruct(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	u := &imageusecase.ImageUsecaseImpl{
		DB:              gormDB,
		ImageRepository: &mock.ImageRepositoryMock{},
	}

	err := u.DeleteImage(context.Background(), dto.DeleteImageRequest{ID: 0})

	require.NotNil(t, err)
}

func TestImageUsecaseImpl_DeleteImage_Fail_NotOwner(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:              gormDB,
		ImageRepository: imageRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		*image = entity.Image{ID: 5, UserID: 99}
		return nil
	}

	err := u.DeleteImage(ctx, dto.DeleteImageRequest{ID: 5})

	require.NotNil(t, err)
	require.Equal(t, 403, errkit.GetHTTPError(err).HTTPCode)
}

func TestImageUsecaseImpl_DeleteImage_Fail_FindByID(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:              gormDB,
		ImageRepository: imageRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		return assert.AnError
	}

	err := u.DeleteImage(ctx, dto.DeleteImageRequest{ID: 5})

	require.ErrorIs(t, err, assert.AnError)
}

// imageSearchFake stands in for the search backend. The mock has no de-index
// method, and the delete path needs one, so the capability is provided here
// instead of in the generated mock.
type imageSearchFake struct {
	deletedIDs []int64
	deleteErr  error
}

func (f *imageSearchFake) IndexImage(ctx context.Context, document *dto.ImageDocument) error {
	return nil
}

func (f *imageSearchFake) SearchImages(ctx context.Context, imageList *entity.ImageList, cursorCreatedAt time.Time, cursorID int64, limit int) error {
	return nil
}

func (f *imageSearchFake) SearchImagesByCaption(ctx context.Context, imageList *entity.ImageList, query string, cursorCreatedAt time.Time, cursorID int64, limit int) error {
	return nil
}

func (f *imageSearchFake) DeleteImage(ctx context.Context, id int64) error {
	if f.deleteErr != nil {
		return f.deleteErr
	}
	f.deletedIDs = append(f.deletedIDs, id)
	return nil
}

func TestImageUsecaseImpl_DeleteImage_Fail_SearchUnsupported(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:              gormDB,
		ImageRepository: imageRepository,
		ImageSearch:     &mock.ImageSearchMock{},
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})
	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		*image = entity.Image{ID: 5, UserID: 7}
		return nil
	}

	err := u.DeleteImage(ctx, dto.DeleteImageRequest{ID: 5})

	require.Error(t, err)
}

func TestImageUsecaseImpl_DeleteImage_Fail_DeIndexKeepsRow(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}
	imageSearch := &imageSearchFake{deleteErr: assert.AnError}

	u := &imageusecase.ImageUsecaseImpl{
		DB:              gormDB,
		ImageRepository: imageRepository,
		ImageSearch:     imageSearch,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})
	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		*image = entity.Image{ID: 5, UserID: 7}
		return nil
	}
	imageRepository.DeleteByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image) error {
		t.Error("the row must not be deleted when de-indexing fails")
		return nil
	}

	mockDB.ExpectBegin()
	mockDB.ExpectRollback()

	err := u.DeleteImage(ctx, dto.DeleteImageRequest{ID: 5})

	require.ErrorIs(t, err, assert.AnError)
}

func TestImageUsecaseImpl_Explore_Success_FirstPage(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageSearch := &mock.ImageSearchMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:          gormDB,
		ImageSearch: imageSearch,
	}

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	imageSearch.SearchImagesFunc = func(ctx context.Context, imageList *entity.ImageList, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		require.Equal(t, int64(0), cursorID)
		require.Equal(t, dto.DefaultPageLimit+1, limit)
		*imageList = entity.ImageList{
			{ID: 30, UserID: 1, URL: "u30", CreatedAt: base.Add(2 * time.Hour)},
			{ID: 20, UserID: 2, URL: "u20", CreatedAt: base.Add(1 * time.Hour)},
		}
		return nil
	}

	res, err := u.Explore(context.Background(), dto.ExploreRequest{})

	require.Nil(t, err)
	require.Len(t, res.Data, 2)
	require.Empty(t, res.NextCursor)
	require.Equal(t, int64(30), res.Data[0].ID)
}

func TestImageUsecaseImpl_Explore_Success_NextPage(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageSearch := &mock.ImageSearchMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:          gormDB,
		ImageSearch: imageSearch,
	}

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cursor := pagination.Encode(pagination.Cursor{CreatedAt: base, ID: 100})

	imageSearch.SearchImagesFunc = func(ctx context.Context, imageList *entity.ImageList, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		require.Equal(t, int64(100), cursorID)
		require.True(t, base.Equal(cursorCreatedAt))
		require.Equal(t, 3, limit)
		*imageList = entity.ImageList{
			{ID: 3, UserID: 1, CreatedAt: base.Add(-time.Hour)},
			{ID: 2, UserID: 1, CreatedAt: base.Add(-2 * time.Hour)},
			{ID: 1, UserID: 1, CreatedAt: base.Add(-3 * time.Hour)},
		}
		return nil
	}

	req := dto.ExploreRequest{Page: dto.PageRequest{Limit: 2, Cursor: cursor}}
	res, err := u.Explore(context.Background(), req)

	require.Nil(t, err)
	require.Len(t, res.Data, 2)

	next, ok, err := pagination.Decode(res.NextCursor)
	require.Nil(t, err)
	require.True(t, ok)
	require.Equal(t, int64(2), next.ID)
}

func TestImageUsecaseImpl_Explore_Fail_InvalidCursor(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	u := &imageusecase.ImageUsecaseImpl{DB: gormDB}

	req := dto.ExploreRequest{Page: dto.PageRequest{Cursor: "not-a-valid-cursor"}}
	res, err := u.Explore(context.Background(), req)

	require.Equal(t, dto.ExploreResponse{}, res)
	require.NotNil(t, err)
}

func TestImageUsecaseImpl_Explore_Fail_Search(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageSearch := &mock.ImageSearchMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:          gormDB,
		ImageSearch: imageSearch,
	}

	imageSearch.SearchImagesFunc = func(ctx context.Context, imageList *entity.ImageList, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		return assert.AnError
	}

	res, err := u.Explore(context.Background(), dto.ExploreRequest{})

	require.Equal(t, dto.ExploreResponse{}, res)
	require.ErrorIs(t, err, assert.AnError)
}

func TestImageUsecaseImpl_Explore_SkipsSoftDeletedDocuments(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageSearch := &mock.ImageSearchMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:          gormDB,
		ImageSearch: imageSearch,
	}

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	imageSearch.SearchImagesFunc = func(ctx context.Context, imageList *entity.ImageList, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		*imageList = entity.ImageList{
			{ID: 30, UserID: 1, CreatedAt: base.Add(2 * time.Hour)},
			{ID: 20, UserID: 2, CreatedAt: base.Add(time.Hour), DeletedAt: gorm.DeletedAt{Time: base, Valid: true}},
		}
		return nil
	}

	res, err := u.Explore(context.Background(), dto.ExploreRequest{})

	require.Nil(t, err)
	require.Len(t, res.Data, 1)
	require.Equal(t, int64(30), res.Data[0].ID)
}

func TestImageUsecaseImpl_GetFeed_Success_FirstPage(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	repostRepository := &mock.RepostRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:               gormDB,
		RepostRepository: repostRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	repostRepository.FindImagesByFollowerIDFunc = func(ctx context.Context, db *gorm.DB, imageList *entity.ImageActivityList, followerID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		require.Equal(t, int64(7), followerID)
		require.Equal(t, int64(0), cursorID)
		require.Equal(t, dto.DefaultPageLimit+1, limit)
		*imageList = entity.ImageActivityList{
			{Image: entity.Image{ID: 30, UserID: 1, URL: "u30"}, ActivityCreatedAt: base.Add(2 * time.Hour), ActivityID: 30},
			{Image: entity.Image{ID: 20, UserID: 2, URL: "u20"}, ActivityCreatedAt: base.Add(1 * time.Hour), ActivityID: 20},
		}
		return nil
	}

	res, err := u.GetFeed(ctx, dto.FeedRequest{})

	require.Nil(t, err)
	require.Len(t, res.Data, 2)
	require.Empty(t, res.NextCursor)
	require.Equal(t, int64(30), res.Data[0].ID)
}

func TestImageUsecaseImpl_GetFeed_Success_NextPage(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	repostRepository := &mock.RepostRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:               gormDB,
		RepostRepository: repostRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cursor := pagination.Encode(pagination.Cursor{CreatedAt: base, ID: 100})

	repostRepository.FindImagesByFollowerIDFunc = func(ctx context.Context, db *gorm.DB, imageList *entity.ImageActivityList, followerID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		require.Equal(t, int64(100), cursorID)
		require.True(t, base.Equal(cursorCreatedAt))
		require.Equal(t, 3, limit)
		*imageList = entity.ImageActivityList{
			{Image: entity.Image{ID: 3, UserID: 1}, ActivityCreatedAt: base.Add(-time.Hour), ActivityID: 3},
			{Image: entity.Image{ID: 2, UserID: 1}, ActivityCreatedAt: base.Add(-2 * time.Hour), ActivityID: 2},
			{Image: entity.Image{ID: 1, UserID: 1}, ActivityCreatedAt: base.Add(-3 * time.Hour), ActivityID: 1},
		}
		return nil
	}

	req := dto.FeedRequest{Page: dto.PageRequest{Limit: 2, Cursor: cursor}}
	res, err := u.GetFeed(ctx, req)

	require.Nil(t, err)
	require.Len(t, res.Data, 2)

	next, ok, err := pagination.Decode(res.NextCursor)
	require.Nil(t, err)
	require.True(t, ok)
	require.Equal(t, int64(2), next.ID)
}

func TestImageUsecaseImpl_GetFeed_Success_IncludesRepostedBy(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	repostRepository := &mock.RepostRepositoryMock{}
	userRepository := &mock.UserRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:               gormDB,
		RepostRepository: repostRepository,
		UserRepository:   userRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	repostRepository.FindImagesByFollowerIDFunc = func(ctx context.Context, db *gorm.DB, imageList *entity.ImageActivityList, followerID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		*imageList = entity.ImageActivityList{
			{Image: entity.Image{ID: 30, UserID: 1}, ActivityCreatedAt: base, ActivityID: -4, RepostID: 4, RepostedByUserID: 2},
			{Image: entity.Image{ID: 20, UserID: 1}, ActivityCreatedAt: base.Add(-time.Hour), ActivityID: 20},
		}
		return nil
	}
	userRepository.FindByIDsFunc = func(ctx context.Context, db *gorm.DB, userList *entity.UserList, ids []int64) error {
		require.Equal(t, []int64{2}, ids)
		*userList = entity.UserList{{ID: 2, Username: "reposter"}}
		return nil
	}

	res, err := u.GetFeed(ctx, dto.FeedRequest{})

	require.Nil(t, err)
	require.Len(t, res.Data, 2)
	require.NotNil(t, res.Data[0].RepostedBy)
	require.Equal(t, "reposter", res.Data[0].RepostedBy.Username)
	require.Nil(t, res.Data[1].RepostedBy)
}

func TestImageUsecaseImpl_GetFeed_Fail_InvalidCursor(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	u := &imageusecase.ImageUsecaseImpl{DB: gormDB}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	req := dto.FeedRequest{Page: dto.PageRequest{Cursor: "not-a-valid-cursor"}}
	res, err := u.GetFeed(ctx, req)

	require.Equal(t, dto.FeedResponse{}, res)
	require.NotNil(t, err)
}

func TestImageUsecaseImpl_GetFeed_Fail_Repository(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	repostRepository := &mock.RepostRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:               gormDB,
		RepostRepository: repostRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	repostRepository.FindImagesByFollowerIDFunc = func(ctx context.Context, db *gorm.DB, imageList *entity.ImageActivityList, followerID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		return assert.AnError
	}

	res, err := u.GetFeed(ctx, dto.FeedRequest{})

	require.Equal(t, dto.FeedResponse{}, res)
	require.ErrorIs(t, err, assert.AnError)
}

func TestImageUsecaseImpl_GetImage_Success(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	ImageRepository := &mock.ImageRepositoryMock{}
	ImageTagRepository := &mock.ImageTagRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                 gormDB,
		ImageRepository:    ImageRepository,
		ImageTagRepository: ImageTagRepository,
	}

	req := &dto.GetImageRequest{
		ID: 100,
	}

	ImageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.Image, id int64) error {
		entityMoqParam.ID = 100
		entityMoqParam.UserID = 1
		entityMoqParam.URL = "url"
		return nil
	}
	ImageTagRepository.FindByImageIDFunc = func(ctx context.Context, db *gorm.DB, tagList *entity.ImageTagList, imageID int64) error {
		return nil
	}

	res, err := u.GetImage(context.Background(), *req)

	expected := dto.ImageResponse{
		ID:          100,
		UserID:      1,
		URL:         "url",
		TaggedUsers: dto.TaggedUserResponseList{},
		CreatedAt:   time.Time{},
		UpdatedAt:   time.Time{},
	}

	require.Equal(t, expected, res)
	require.Nil(t, err)
}

func TestImageUsecaseImpl_GetImage_Fail_ValidateStruct(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	u := &imageusecase.ImageUsecaseImpl{
		DB: gormDB,
	}

	req := &dto.GetImageRequest{}

	res, err := u.GetImage(context.Background(), *req)

	require.Equal(t, dto.ImageResponse{}, res)
	require.NotNil(t, err)
	var verrs validator.ValidationErrors
	require.ErrorAs(t, err, &verrs)
}

func TestImageUsecaseImpl_GetImage_Fail_FindByID(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	ImageRepository := &mock.ImageRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:              gormDB,
		ImageRepository: ImageRepository,
	}

	req := &dto.GetImageRequest{
		ID: 100,
	}

	ImageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.Image, id int64) error {
		return assert.AnError
	}

	res, err := u.GetImage(context.Background(), *req)

	require.Equal(t, dto.ImageResponse{}, res)
	require.NotNil(t, err)
	require.ErrorIs(t, err, assert.AnError)
}

func TestImageUsecaseImpl_GetLike_Success_FirstPage(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	likeRepository := &mock.LikeRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:             gormDB,
		LikeRepository: likeRepository,
	}

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	likeRepository.FindByImageIDFunc = func(ctx context.Context, db *gorm.DB, likeList *entity.LikeList, imageID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		require.Equal(t, int64(100), imageID)
		require.Equal(t, int64(0), cursorID)
		require.Equal(t, dto.DefaultPageLimit+1, limit)
		*likeList = entity.LikeList{
			{ID: 30, ImageID: 100, CreatedAt: base.Add(2 * time.Hour)},
			{ID: 20, ImageID: 100, CreatedAt: base.Add(1 * time.Hour)},
		}
		return nil
	}

	res, err := u.GetLike(context.Background(), dto.GetLikeRequest{ImageID: 100})

	require.Nil(t, err)
	require.Len(t, res.Data, 2)
	require.Empty(t, res.NextCursor)
	require.Equal(t, int64(30), res.Data[0].ID)
}

func TestImageUsecaseImpl_GetLike_Success_NextPage(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	likeRepository := &mock.LikeRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:             gormDB,
		LikeRepository: likeRepository,
	}

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cursor := pagination.Encode(pagination.Cursor{CreatedAt: base, ID: 100})

	likeRepository.FindByImageIDFunc = func(ctx context.Context, db *gorm.DB, likeList *entity.LikeList, imageID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		require.Equal(t, int64(100), cursorID)
		require.True(t, base.Equal(cursorCreatedAt))
		require.Equal(t, 3, limit)
		*likeList = entity.LikeList{
			{ID: 3, ImageID: 100, CreatedAt: base.Add(-time.Hour)},
			{ID: 2, ImageID: 100, CreatedAt: base.Add(-2 * time.Hour)},
			{ID: 1, ImageID: 100, CreatedAt: base.Add(-3 * time.Hour)},
		}
		return nil
	}

	req := dto.GetLikeRequest{ImageID: 100, Page: dto.PageRequest{Limit: 2, Cursor: cursor}}
	res, err := u.GetLike(context.Background(), req)

	require.Nil(t, err)
	require.Len(t, res.Data, 2)

	next, ok, err := pagination.Decode(res.NextCursor)
	require.Nil(t, err)
	require.True(t, ok)
	require.Equal(t, int64(2), next.ID)
}

func TestImageUsecaseImpl_GetLike_Fail_InvalidCursor(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	u := &imageusecase.ImageUsecaseImpl{DB: gormDB}

	req := dto.GetLikeRequest{ImageID: 100, Page: dto.PageRequest{Cursor: "not-a-valid-cursor"}}
	res, err := u.GetLike(context.Background(), req)

	require.Equal(t, dto.LikesResponse{}, res)
	require.NotNil(t, err)
}

func TestImageUsecaseImpl_GetComment_Success_FirstPage(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	commentRepository := &mock.CommentRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                gormDB,
		CommentRepository: commentRepository,
	}

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	commentRepository.FindTopLevelByImageIDFunc = func(ctx context.Context, db *gorm.DB, commentList *entity.CommentList, imageID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		require.Equal(t, int64(100), imageID)
		require.Equal(t, int64(0), cursorID)
		require.Equal(t, dto.DefaultPageLimit+1, limit)
		*commentList = entity.CommentList{
			{ID: 30, ImageID: 100, Comment: "c30", CreatedAt: base.Add(2 * time.Hour)},
			{ID: 20, ImageID: 100, Comment: "c20", CreatedAt: base.Add(1 * time.Hour)},
		}
		return nil
	}
	commentRepository.FindRepliesByParentIDsFunc = func(ctx context.Context, db *gorm.DB, commentList *entity.CommentList, parentIDs []int64) error {
		require.Equal(t, []int64{30, 20}, parentIDs)
		return nil
	}

	res, err := u.GetComment(context.Background(), dto.GetCommentRequest{ImageID: 100})

	require.Nil(t, err)
	require.Len(t, res.Data, 2)
	require.Empty(t, res.NextCursor)
	require.Equal(t, int64(30), res.Data[0].ID)
}

func TestImageUsecaseImpl_GetComment_Success_NextPage(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	commentRepository := &mock.CommentRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                gormDB,
		CommentRepository: commentRepository,
	}

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cursor := pagination.Encode(pagination.Cursor{CreatedAt: base, ID: 100})

	commentRepository.FindTopLevelByImageIDFunc = func(ctx context.Context, db *gorm.DB, commentList *entity.CommentList, imageID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		require.Equal(t, int64(100), cursorID)
		require.True(t, base.Equal(cursorCreatedAt))
		require.Equal(t, 3, limit)
		*commentList = entity.CommentList{
			{ID: 3, ImageID: 100, CreatedAt: base.Add(-time.Hour)},
			{ID: 2, ImageID: 100, CreatedAt: base.Add(-2 * time.Hour)},
			{ID: 1, ImageID: 100, CreatedAt: base.Add(-3 * time.Hour)},
		}
		return nil
	}
	commentRepository.FindRepliesByParentIDsFunc = func(ctx context.Context, db *gorm.DB, commentList *entity.CommentList, parentIDs []int64) error {
		require.Equal(t, []int64{3, 2}, parentIDs)
		return nil
	}

	req := dto.GetCommentRequest{ImageID: 100, Page: dto.PageRequest{Limit: 2, Cursor: cursor}}
	res, err := u.GetComment(context.Background(), req)

	require.Nil(t, err)
	require.Len(t, res.Data, 2)

	next, ok, err := pagination.Decode(res.NextCursor)
	require.Nil(t, err)
	require.True(t, ok)
	require.Equal(t, int64(2), next.ID)
}

func TestImageUsecaseImpl_GetComment_Success_WithReplies(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	commentRepository := &mock.CommentRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                gormDB,
		CommentRepository: commentRepository,
	}

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	parentID := int64(30)
	commentRepository.FindTopLevelByImageIDFunc = func(ctx context.Context, db *gorm.DB, commentList *entity.CommentList, imageID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		*commentList = entity.CommentList{
			{ID: 30, ImageID: 100, Comment: "parent", CreatedAt: base.Add(2 * time.Hour)},
			{ID: 20, ImageID: 100, Comment: "solo", CreatedAt: base.Add(1 * time.Hour)},
		}
		return nil
	}
	commentRepository.FindRepliesByParentIDsFunc = func(ctx context.Context, db *gorm.DB, commentList *entity.CommentList, parentIDs []int64) error {
		*commentList = entity.CommentList{
			{ID: 41, ImageID: 100, ParentCommentID: &parentID, Comment: "r1", CreatedAt: base.Add(3 * time.Hour)},
			{ID: 42, ImageID: 100, ParentCommentID: &parentID, Comment: "r2", CreatedAt: base.Add(4 * time.Hour)},
		}
		return nil
	}

	res, err := u.GetComment(context.Background(), dto.GetCommentRequest{ImageID: 100})

	require.Nil(t, err)
	require.Len(t, res.Data, 2)
	require.Len(t, res.Data[0].Replies, 2)
	require.Equal(t, int64(41), res.Data[0].Replies[0].ID)
	require.Equal(t, int64(42), res.Data[0].Replies[1].ID)
	require.Empty(t, res.Data[1].Replies)
	require.Nil(t, res.Data[0].ParentCommentID)
}

func TestImageUsecaseImpl_GetComment_Fail_InvalidCursor(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	u := &imageusecase.ImageUsecaseImpl{DB: gormDB}

	req := dto.GetCommentRequest{ImageID: 100, Page: dto.PageRequest{Cursor: "not-a-valid-cursor"}}
	res, err := u.GetComment(context.Background(), req)

	require.Equal(t, dto.CommentsResponse{}, res)
	require.NotNil(t, err)
}

func TestImageUsecaseImpl_GetUserImages_Success_FirstPage(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	repostRepository := &mock.RepostRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:               gormDB,
		RepostRepository: repostRepository,
	}

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	repostRepository.FindImagesByUserIDFunc = func(ctx context.Context, db *gorm.DB, imageList *entity.ImageActivityList, userID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		require.Equal(t, int64(5), userID)
		require.Equal(t, int64(0), cursorID)
		require.Equal(t, dto.DefaultPageLimit+1, limit)
		*imageList = entity.ImageActivityList{
			{Image: entity.Image{ID: 30, UserID: 5, URL: "u30"}, ActivityCreatedAt: base.Add(2 * time.Hour), ActivityID: 30},
			{Image: entity.Image{ID: 20, UserID: 5, URL: "u20"}, ActivityCreatedAt: base.Add(1 * time.Hour), ActivityID: 20},
		}
		return nil
	}

	res, err := u.GetUserImages(context.Background(), dto.UserImagesRequest{UserID: 5})

	require.Nil(t, err)
	require.Len(t, res.Data, 2)
	require.Empty(t, res.NextCursor)
	require.Equal(t, int64(30), res.Data[0].ID)
	require.Nil(t, res.Data[0].RepostedBy)
}

func TestImageUsecaseImpl_GetUserImages_Success_NextPage(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	repostRepository := &mock.RepostRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:               gormDB,
		RepostRepository: repostRepository,
	}

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cursor := pagination.Encode(pagination.Cursor{CreatedAt: base, ID: 100})

	repostRepository.FindImagesByUserIDFunc = func(ctx context.Context, db *gorm.DB, imageList *entity.ImageActivityList, userID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		require.Equal(t, int64(100), cursorID)
		require.True(t, base.Equal(cursorCreatedAt))
		require.Equal(t, 3, limit)
		*imageList = entity.ImageActivityList{
			{Image: entity.Image{ID: 3, UserID: 5}, ActivityCreatedAt: base.Add(-time.Hour), ActivityID: 3},
			{Image: entity.Image{ID: 2, UserID: 5}, ActivityCreatedAt: base.Add(-2 * time.Hour), ActivityID: 2},
			{Image: entity.Image{ID: 1, UserID: 5}, ActivityCreatedAt: base.Add(-3 * time.Hour), ActivityID: 1},
		}
		return nil
	}

	req := dto.UserImagesRequest{UserID: 5, Page: dto.PageRequest{Limit: 2, Cursor: cursor}}
	res, err := u.GetUserImages(context.Background(), req)

	require.Nil(t, err)
	require.Len(t, res.Data, 2)

	next, ok, err := pagination.Decode(res.NextCursor)
	require.Nil(t, err)
	require.True(t, ok)
	require.Equal(t, int64(2), next.ID)
}

func TestImageUsecaseImpl_GetUserImages_Success_IncludesRepostedBy(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	repostRepository := &mock.RepostRepositoryMock{}
	userRepository := &mock.UserRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:               gormDB,
		RepostRepository: repostRepository,
		UserRepository:   userRepository,
	}

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	repostRepository.FindImagesByUserIDFunc = func(ctx context.Context, db *gorm.DB, imageList *entity.ImageActivityList, userID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		*imageList = entity.ImageActivityList{
			{Image: entity.Image{ID: 30, UserID: 5}, ActivityCreatedAt: base, ActivityID: -9, RepostID: 9, RepostedByUserID: 5},
		}
		return nil
	}
	userRepository.FindByIDsFunc = func(ctx context.Context, db *gorm.DB, userList *entity.UserList, ids []int64) error {
		require.Equal(t, []int64{5}, ids)
		*userList = entity.UserList{{ID: 5, Username: "reposter"}}
		return nil
	}

	res, err := u.GetUserImages(context.Background(), dto.UserImagesRequest{UserID: 5})

	require.Nil(t, err)
	require.Len(t, res.Data, 1)
	require.NotNil(t, res.Data[0].RepostedBy)
	require.Equal(t, "reposter", res.Data[0].RepostedBy.Username)
}

func TestImageUsecaseImpl_GetUserImages_Fail_InvalidCursor(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	u := &imageusecase.ImageUsecaseImpl{DB: gormDB}

	req := dto.UserImagesRequest{UserID: 5, Page: dto.PageRequest{Cursor: "not-a-valid-cursor"}}
	res, err := u.GetUserImages(context.Background(), req)

	require.Equal(t, dto.UserImagesResponse{}, res)
	require.NotNil(t, err)
}

func TestImageUsecaseImpl_GetUserImages_Fail_Repository(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	repostRepository := &mock.RepostRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:               gormDB,
		RepostRepository: repostRepository,
	}

	repostRepository.FindImagesByUserIDFunc = func(ctx context.Context, db *gorm.DB, imageList *entity.ImageActivityList, userID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		return assert.AnError
	}

	res, err := u.GetUserImages(context.Background(), dto.UserImagesRequest{UserID: 5})

	require.Equal(t, dto.UserImagesResponse{}, res)
	require.ErrorIs(t, err, assert.AnError)
}

func TestImageUsecaseImpl_GetImage_ReturnsTaggedUsers(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}
	imageTagRepository := &mock.ImageTagRepositoryMock{}
	userRepository := &mock.UserRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                 gormDB,
		ImageRepository:    imageRepository,
		ImageTagRepository: imageTagRepository,
		UserRepository:     userRepository,
	}

	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		*image = entity.Image{ID: 10, UserID: 1, URL: "u"}
		return nil
	}

	x, y := 0.25, 0.75
	imageTagRepository.FindByImageIDFunc = func(ctx context.Context, db *gorm.DB, tagList *entity.ImageTagList, imageID int64) error {
		*tagList = entity.ImageTagList{
			{ImageID: 10, TaggedUserID: 2, X: &x, Y: &y},
			{ImageID: 10, TaggedUserID: 3},
		}
		return nil
	}
	userRepository.FindByIDsFunc = func(ctx context.Context, db *gorm.DB, userList *entity.UserList, ids []int64) error {
		require.ElementsMatch(t, []int64{2, 3}, ids)
		*userList = entity.UserList{
			{ID: 3, Username: "three", Name: "Three"},
			{ID: 2, Username: "two", Name: "Two", AvatarURL: "avatar"},
		}
		return nil
	}

	res, err := u.GetImage(context.Background(), dto.GetImageRequest{ID: 10})

	require.Nil(t, err)
	require.Len(t, res.TaggedUsers, 2)
	require.Equal(t, int64(2), res.TaggedUsers[0].UserID)
	require.Equal(t, "two", res.TaggedUsers[0].Username)
	require.Equal(t, "avatar", res.TaggedUsers[0].AvatarURL)
	require.Equal(t, &x, res.TaggedUsers[0].X)
	require.Equal(t, &y, res.TaggedUsers[0].Y)
	require.Equal(t, int64(3), res.TaggedUsers[1].UserID)
}

func TestImageUsecaseImpl_GetTaggedImages_Success(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	userRepository := &mock.UserRepositoryMock{}
	imageTagRepository := &mock.ImageTagRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                 gormDB,
		UserRepository:     userRepository,
		ImageTagRepository: imageTagRepository,
	}

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	userRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		*user = entity.User{ID: 5}
		return nil
	}
	imageTagRepository.FindImagesByTaggedUserIDFunc = func(ctx context.Context, db *gorm.DB, imageList *entity.ImageList, taggedUserID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		require.Equal(t, int64(5), taggedUserID)
		require.Equal(t, 2, limit)
		*imageList = entity.ImageList{
			{ID: 30, UserID: 1, CreatedAt: base.Add(2 * time.Hour)},
			{ID: 20, UserID: 1, CreatedAt: base.Add(time.Hour)},
		}
		return nil
	}

	res, err := u.GetTaggedImages(context.Background(), dto.TaggedImagesRequest{UserID: 5, Page: dto.PageRequest{Limit: 1}})

	require.Nil(t, err)
	require.Len(t, res.Data, 1)
	require.Equal(t, int64(30), res.Data[0].ID)
	require.NotEmpty(t, res.NextCursor)
}

func TestImageUsecaseImpl_GetTaggedImages_Fail_UserNotFound(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	userRepository := &mock.UserRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:             gormDB,
		UserRepository: userRepository,
	}

	userRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		return errkit.SetCode(assert.AnError, 404)
	}

	res, err := u.GetTaggedImages(context.Background(), dto.TaggedImagesRequest{UserID: 5})

	require.Equal(t, dto.TaggedImagesResponse{}, res)
	require.ErrorIs(t, err, assert.AnError)
}

func TestImageUsecaseImpl_UpdateImage_ResyncsTags(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}
	imageTagRepository := &mock.ImageTagRepositoryMock{}
	userRepository := &mock.UserRepositoryMock{}
	imageProducer := &mock.ImageProducerMock{}
	notifUsecase := &mock.NotifUsecaseMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                 gormDB,
		ImageRepository:    imageRepository,
		ImageTagRepository: imageTagRepository,
		UserRepository:     userRepository,
		ImageProducer:      imageProducer,
		NotifUsecase:       notifUsecase,
		HashtagUsecase: &mock.HashtagUsecaseMock{
			SyncImageHashtagsFunc: func(ctx context.Context, db *gorm.DB, req dto.SyncImageHashtagsRequest) error {
				return nil
			},
		},
	}
	imageProducer.SendMentionSyncFunc = func(ctx context.Context, db *gorm.DB, event *dto.MentionSyncEvent) error {
		return nil
	}

	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		*image = entity.Image{ID: 5, UserID: 7}
		return nil
	}
	imageRepository.UpdateCaptionByIDFunc = func(ctx context.Context, db *gorm.DB, id int64, caption string) error {
		return nil
	}
	userRepository.FindByIDsFunc = func(ctx context.Context, db *gorm.DB, userList *entity.UserList, ids []int64) error {
		require.ElementsMatch(t, []int64{1, 2, 99, 3}, ids)
		*userList = entity.UserList{{ID: 1}, {ID: 2}, {ID: 3}}
		return nil
	}

	var stored entity.ImageTagList
	imageTagRepository.ReplaceImageTagsFunc = func(ctx context.Context, db *gorm.DB, imageID int64, tagList entity.ImageTagList) error {
		require.Equal(t, int64(5), imageID)
		stored = tagList
		return nil
	}

	var synced []int64
	notifUsecase.SyncTagsFunc = func(ctx context.Context, req dto.SyncNotificationTagsRequest) error {
		require.Equal(t, int64(5), req.ImageID)
		require.Equal(t, int64(7), req.ActorID)
		synced = req.UserIDs
		return nil
	}

	mockDB.ExpectBegin()
	mockDB.ExpectCommit()

	x := 0.5
	err := u.UpdateImage(ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7}), dto.UpdateImageRequest{
		ID:      5,
		Caption: "caption",
		Tags: dto.ImageTagInputList{
			{UserID: 1, X: &x},
			{UserID: 2},
			{UserID: 99},
		},
		TaggedUserIDs: []int64{3, 1},
	})

	require.Nil(t, err)
	require.Len(t, stored, 3)
	require.Equal(t, int64(1), stored[0].TaggedUserID)
	require.Equal(t, &x, stored[0].X)
	require.Equal(t, int64(3), stored[2].TaggedUserID)
	require.Equal(t, []int64{1, 2, 3}, synced)
}

func TestImageUsecaseImpl_ConfirmUpload_StoresAndNotifiesTags(t *testing.T) {
	cfg := config.NewConfig()
	gormDB, mockDB := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}
	imageTagRepository := &mock.ImageTagRepositoryMock{}
	userRepository := &mock.UserRepositoryMock{}
	imageProducer := &mock.ImageProducerMock{}
	s3Client := &mock.S3ClientMock{}
	notifUsecase := &mock.NotifUsecaseMock{}

	u := &imageusecase.ImageUsecaseImpl{
		Cfg:                cfg,
		DB:                 gormDB,
		ImageRepository:    imageRepository,
		ImageTagRepository: imageTagRepository,
		UserRepository:     userRepository,
		ImageProducer:      imageProducer,
		S3Client:           s3Client,
		NotifUsecase:       notifUsecase,
		HashtagUsecase: &mock.HashtagUsecaseMock{
			SyncImageHashtagsFunc: func(ctx context.Context, db *gorm.DB, req dto.SyncImageHashtagsRequest) error {
				return nil
			},
		},
	}

	s3Client.ObjectExistsFunc = func(ctx context.Context, req dto.S3ObjectExistsRequest) (dto.S3ObjectExistsResponse, error) {
		return dto.S3ObjectExistsResponse{Exists: true}, nil
	}
	imageRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image) error {
		image.ID = 11
		return nil
	}
	userRepository.FindByIDsFunc = func(ctx context.Context, db *gorm.DB, userList *entity.UserList, ids []int64) error {
		require.ElementsMatch(t, []int64{2, 3}, ids)
		*userList = entity.UserList{{ID: 2}, {ID: 3}}
		return nil
	}
	var stored entity.ImageTagList
	imageTagRepository.ReplaceImageTagsFunc = func(ctx context.Context, db *gorm.DB, imageID int64, tagList entity.ImageTagList) error {
		require.Equal(t, int64(11), imageID)
		stored = tagList
		return nil
	}
	imageProducer.SendImageUploadedFunc = func(ctx context.Context, db *gorm.DB, event *dto.ImageUploadedEvent) error {
		return nil
	}
	imageProducer.SendMentionSyncFunc = func(ctx context.Context, db *gorm.DB, event *dto.MentionSyncEvent) error {
		return nil
	}
	var synced []int64
	notifUsecase.SyncTagsFunc = func(ctx context.Context, req dto.SyncNotificationTagsRequest) error {
		require.Equal(t, int64(11), req.ImageID)
		synced = req.UserIDs
		return nil
	}

	mockDB.ExpectBegin()
	mockDB.ExpectCommit()

	_, err := u.ConfirmUpload(ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "owner"}), dto.ConfirmUploadImageRequest{
		Key:           "owner/file.png",
		Caption:       "caption",
		Tags:          dto.ImageTagInputList{{UserID: 2}},
		TaggedUserIDs: []int64{3, 2},
	})

	require.Nil(t, err)
	require.Len(t, stored, 2)
	require.Equal(t, []int64{2, 3}, synced)
}

func TestImageUsecaseImpl_Like_Success(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	LikeRepository := &mock.LikeRepositoryMock{}
	ImageProducer := &mock.ImageProducerMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:             gormDB,
		LikeRepository: LikeRepository,
		ImageProducer:  ImageProducer,
	}

	req := &dto.LikeImageRequest{
		ImageID: 100,
	}

	LikeRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.Like) error {
		return nil
	}

	ImageProducer.SendImageLikedFunc = func(ctx context.Context, db *gorm.DB, event *dto.ImageLikedEvent) error {
		return nil
	}

	ctx := context.Background()
	ctx = ctxuserauth.Set(ctx, &dto.UserAuth{ID: 1})

	mockDB.ExpectBegin()
	mockDB.ExpectCommit()

	err := u.Like(ctx, *req)

	require.Nil(t, err)
}

func TestImageUsecaseImpl_Like_Success_AlreadyExists(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	LikeRepository := &mock.LikeRepositoryMock{}
	// ImageProducer is left without funcs on purpose: a duplicate like must not
	// publish a counter event, so any call would panic and fail the test.
	ImageProducer := &mock.ImageProducerMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:             gormDB,
		LikeRepository: LikeRepository,
		ImageProducer:  ImageProducer,
	}

	LikeRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.Like) error {
		// Mirrors the repository, which wraps the sentinel with its call site.
		return errkit.AddFuncName(repository.ErrAlreadyExists, "imageusecase_test.TestImageUsecaseImpl_Like_Success_AlreadyExists")
	}

	ctx := context.Background()
	ctx = ctxuserauth.Set(ctx, &dto.UserAuth{ID: 1})

	mockDB.ExpectBegin()
	mockDB.ExpectCommit()

	err := u.Like(ctx, dto.LikeImageRequest{ImageID: 100})

	require.Nil(t, err)
}

func TestImageUsecaseImpl_Like_Fail_ValidateStruct(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	u := &imageusecase.ImageUsecaseImpl{
		DB: gormDB,
	}

	req := &dto.LikeImageRequest{}

	err := u.Like(context.Background(), *req)

	require.NotNil(t, err)
	var verrs validator.ValidationErrors
	require.ErrorAs(t, err, &verrs)
}

func TestImageUsecaseImpl_Like_Fail_Create(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	LikeRepository := &mock.LikeRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:             gormDB,
		LikeRepository: LikeRepository,
	}

	req := &dto.LikeImageRequest{
		ImageID: 100,
	}

	LikeRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.Like) error {
		return assert.AnError
	}

	ctx := context.Background()
	ctx = ctxuserauth.Set(ctx, &dto.UserAuth{ID: 1})

	mockDB.ExpectBegin()
	mockDB.ExpectRollback()

	err := u.Like(ctx, *req)

	require.NotNil(t, err)
	require.ErrorIs(t, err, assert.AnError)
}

func TestImageUsecaseImpl_Like_Fail_Send(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	LikeRepository := &mock.LikeRepositoryMock{}
	ImageProducer := &mock.ImageProducerMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:             gormDB,
		LikeRepository: LikeRepository,
		ImageProducer:  ImageProducer,
	}

	req := &dto.LikeImageRequest{
		ImageID: 100,
	}

	LikeRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.Like) error {
		return nil
	}

	ImageProducer.SendImageLikedFunc = func(ctx context.Context, db *gorm.DB, event *dto.ImageLikedEvent) error {
		return assert.AnError
	}

	ctx := context.Background()
	ctx = ctxuserauth.Set(ctx, &dto.UserAuth{ID: 1})

	mockDB.ExpectBegin()
	mockDB.ExpectRollback()

	err := u.Like(ctx, *req)

	require.NotNil(t, err)
	require.ErrorIs(t, err, assert.AnError)
}

func TestImageUsecaseImpl_SearchImages_Success_FirstPage(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageSearch := &mock.ImageSearchMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:          gormDB,
		ImageSearch: imageSearch,
	}

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	imageSearch.SearchImagesByCaptionFunc = func(ctx context.Context, imageList *entity.ImageList, query string, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		require.Equal(t, "coffee", query)
		require.Equal(t, int64(0), cursorID)
		require.Equal(t, dto.DefaultPageLimit+1, limit)
		*imageList = entity.ImageList{
			{ID: 30, UserID: 1, Caption: "coffee beans", CreatedAt: base.Add(2 * time.Hour)},
			{ID: 20, UserID: 2, Caption: "coffee cup", CreatedAt: base.Add(1 * time.Hour)},
		}
		return nil
	}

	res, err := u.SearchImages(context.Background(), dto.SearchImagesRequest{Query: "coffee"})

	require.Nil(t, err)
	require.Len(t, res.Data, 2)
	require.Empty(t, res.NextCursor)
	require.Equal(t, int64(30), res.Data[0].ID)
}

func TestImageUsecaseImpl_SearchImages_Success_NextPage(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageSearch := &mock.ImageSearchMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:          gormDB,
		ImageSearch: imageSearch,
	}

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cursor := pagination.Encode(pagination.Cursor{CreatedAt: base, ID: 100})

	imageSearch.SearchImagesByCaptionFunc = func(ctx context.Context, imageList *entity.ImageList, query string, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		require.Equal(t, int64(100), cursorID)
		require.True(t, base.Equal(cursorCreatedAt))
		require.Equal(t, 3, limit)
		*imageList = entity.ImageList{
			{ID: 3, UserID: 1, CreatedAt: base.Add(-time.Hour)},
			{ID: 2, UserID: 1, CreatedAt: base.Add(-2 * time.Hour)},
			{ID: 1, UserID: 1, CreatedAt: base.Add(-3 * time.Hour)},
		}
		return nil
	}

	req := dto.SearchImagesRequest{Query: "coffee", Page: dto.PageRequest{Limit: 2, Cursor: cursor}}
	res, err := u.SearchImages(context.Background(), req)

	require.Nil(t, err)
	require.Len(t, res.Data, 2)

	next, ok, err := pagination.Decode(res.NextCursor)
	require.Nil(t, err)
	require.True(t, ok)
	require.Equal(t, int64(2), next.ID)
}

func TestImageUsecaseImpl_SearchImages_Fail_InvalidCursor(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	u := &imageusecase.ImageUsecaseImpl{DB: gormDB}

	req := dto.SearchImagesRequest{Query: "coffee", Page: dto.PageRequest{Cursor: "not-a-valid-cursor"}}
	res, err := u.SearchImages(context.Background(), req)

	require.Equal(t, dto.SearchImagesResponse{}, res)
	require.NotNil(t, err)
}

func TestImageUsecaseImpl_SearchImages_Fail_Search(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageSearch := &mock.ImageSearchMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:          gormDB,
		ImageSearch: imageSearch,
	}

	imageSearch.SearchImagesByCaptionFunc = func(ctx context.Context, imageList *entity.ImageList, query string, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		return assert.AnError
	}

	res, err := u.SearchImages(context.Background(), dto.SearchImagesRequest{Query: "coffee"})

	require.Equal(t, dto.SearchImagesResponse{}, res)
	require.ErrorIs(t, err, assert.AnError)
}

func TestImageUsecaseImpl_SearchImages_SkipsSoftDeletedDocuments(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageSearch := &mock.ImageSearchMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:          gormDB,
		ImageSearch: imageSearch,
	}

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	imageSearch.SearchImagesByCaptionFunc = func(ctx context.Context, imageList *entity.ImageList, query string, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		*imageList = entity.ImageList{
			{ID: 20, UserID: 2, Caption: "coffee cup", CreatedAt: base.Add(time.Hour), DeletedAt: gorm.DeletedAt{Time: base, Valid: true}},
			{ID: 30, UserID: 1, Caption: "coffee beans", CreatedAt: base.Add(2 * time.Hour)},
		}
		return nil
	}

	res, err := u.SearchImages(context.Background(), dto.SearchImagesRequest{Query: "coffee"})

	require.Nil(t, err)
	require.Len(t, res.Data, 1)
	require.Equal(t, int64(30), res.Data[0].ID)
}

func TestImageUsecaseImpl_SyncImageToElasticsearch_Success(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}
	imageSearch := &mock.ImageSearchMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:              gormDB,
		ImageRepository: imageRepository,
		ImageSearch:     imageSearch,
	}

	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		require.Equal(t, int64(9), id)
		*image = entity.Image{ID: 9, UserID: 1}
		return nil
	}

	var indexed dto.ImageDocument
	imageSearch.IndexImageFunc = func(ctx context.Context, document *dto.ImageDocument) error {
		indexed = *document
		return nil
	}

	err := u.SyncImageToElasticsearch(context.Background(), dto.SyncImageToElasticsearchRequest{ID: 9, Caption: "cap"})

	require.Nil(t, err)
	require.Equal(t, int64(9), indexed.ID)
}

func TestImageUsecaseImpl_SyncImageToElasticsearch_SkipsDeletedImage(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}
	imageSearch := &mock.ImageSearchMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:              gormDB,
		ImageRepository: imageRepository,
		ImageSearch:     imageSearch,
	}

	// FindByID hides soft-deleted rows, so a deleted image looks like a missing one.
	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		return errkit.SetCode(errors.New("record not found"), http.StatusNotFound)
	}

	imageSearch.IndexImageFunc = func(ctx context.Context, document *dto.ImageDocument) error {
		t.Error("a deleted image must not be re-indexed")
		return nil
	}

	err := u.SyncImageToElasticsearch(context.Background(), dto.SyncImageToElasticsearchRequest{ID: 9})

	require.Nil(t, err)
	require.Empty(t, imageSearch.IndexImageCalls())
}

func TestImageUsecaseImpl_SyncImageToElasticsearch_Fail_FindByID(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:              gormDB,
		ImageRepository: imageRepository,
		ImageSearch:     &mock.ImageSearchMock{},
	}

	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		return assert.AnError
	}

	err := u.SyncImageToElasticsearch(context.Background(), dto.SyncImageToElasticsearchRequest{ID: 9})

	require.ErrorIs(t, err, assert.AnError)
}

func TestImageUsecaseImpl_SyncMentions_ImageCaption(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}
	userRepository := &mock.UserRepositoryMock{}
	notifUsecase := &mock.NotifUsecaseMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:              gormDB,
		ImageRepository: imageRepository,
		UserRepository:  userRepository,
		NotifUsecase:    notifUsecase,
	}

	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		require.Equal(t, int64(10), id)
		*image = entity.Image{ID: 10, UserID: 7, Caption: "thanks @Alice and @bob, not @ghost"}
		return nil
	}

	var gotUsernames []string
	userRepository.FindByUsernamesFunc = func(ctx context.Context, db *gorm.DB, userList *entity.UserList, usernames []string) error {
		gotUsernames = usernames
		*userList = entity.UserList{{ID: 2}, {ID: 3}}
		return nil
	}

	var gotReq dto.SyncNotificationMentionsRequest
	notifUsecase.SyncMentionsFunc = func(ctx context.Context, req dto.SyncNotificationMentionsRequest) error {
		gotReq = req
		return nil
	}

	err := u.SyncMentions(context.Background(), dto.SyncMentionsRequest{
		SourceType: entity.NotificationSourceImage,
		SourceID:   10,
	})

	require.Nil(t, err)
	require.Equal(t, []string{"alice", "bob", "ghost"}, gotUsernames)
	require.Equal(t, dto.SyncNotificationMentionsRequest{
		SourceType: entity.NotificationSourceImage,
		SourceID:   10,
		ActorID:    7,
		ImageID:    10,
		UserIDs:    []int64{2, 3},
	}, gotReq)
}

func TestImageUsecaseImpl_SyncMentions_Comment(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	commentRepository := &mock.CommentRepositoryMock{}
	userRepository := &mock.UserRepositoryMock{}
	notifUsecase := &mock.NotifUsecaseMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                gormDB,
		CommentRepository: commentRepository,
		UserRepository:    userRepository,
		NotifUsecase:      notifUsecase,
	}

	commentRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, comment *entity.Comment, id int64) error {
		require.Equal(t, int64(20), id)
		*comment = entity.Comment{ID: 20, UserID: 4, ImageID: 9, Comment: "hi @carol"}
		return nil
	}
	userRepository.FindByUsernamesFunc = func(ctx context.Context, db *gorm.DB, userList *entity.UserList, usernames []string) error {
		*userList = entity.UserList{{ID: 5}}
		return nil
	}

	var gotReq dto.SyncNotificationMentionsRequest
	notifUsecase.SyncMentionsFunc = func(ctx context.Context, req dto.SyncNotificationMentionsRequest) error {
		gotReq = req
		return nil
	}

	err := u.SyncMentions(context.Background(), dto.SyncMentionsRequest{
		SourceType: entity.NotificationSourceComment,
		SourceID:   20,
	})

	require.Nil(t, err)
	require.Equal(t, dto.SyncNotificationMentionsRequest{
		SourceType: entity.NotificationSourceComment,
		SourceID:   20,
		ActorID:    4,
		ImageID:    9,
		UserIDs:    []int64{5},
	}, gotReq)
}

func TestImageUsecaseImpl_SyncMentions_DeletedSourceClearsMentions(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	commentRepository := &mock.CommentRepositoryMock{}
	notifUsecase := &mock.NotifUsecaseMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                gormDB,
		CommentRepository: commentRepository,
		NotifUsecase:      notifUsecase,
	}

	commentRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, comment *entity.Comment, id int64) error {
		return gorm.ErrRecordNotFound
	}

	var gotReq dto.SyncNotificationMentionsRequest
	notifUsecase.SyncMentionsFunc = func(ctx context.Context, req dto.SyncNotificationMentionsRequest) error {
		gotReq = req
		return nil
	}

	err := u.SyncMentions(context.Background(), dto.SyncMentionsRequest{
		SourceType: entity.NotificationSourceComment,
		SourceID:   20,
	})

	require.Nil(t, err)
	require.Equal(t, dto.SyncNotificationMentionsRequest{
		SourceType: entity.NotificationSourceComment,
		SourceID:   20,
	}, gotReq)
}

func TestImageUsecaseImpl_SyncMentions_UnknownSourceType(t *testing.T) {
	u := &imageusecase.ImageUsecaseImpl{DB: &gorm.DB{}}

	err := u.SyncMentions(context.Background(), dto.SyncMentionsRequest{SourceType: "video", SourceID: 1})

	require.NotNil(t, err)
	require.Equal(t, 400, errkit.GetHTTPError(err).HTTPCode)
}

func TestImageUsecaseImpl_Unlike_Success(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	likeRepository := &mock.LikeRepositoryMock{}
	imageProducer := &mock.ImageProducerMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:             gormDB,
		LikeRepository: likeRepository,
		ImageProducer:  imageProducer,
	}

	likeRepository.DeleteByUserIDAndImageIDFunc = func(ctx context.Context, db *gorm.DB, userID int64, imageID int64) (int64, error) {
		require.Equal(t, int64(1), userID)
		require.Equal(t, int64(100), imageID)
		return 1, nil
	}

	var sentEvent *dto.ImageLikedEvent
	imageProducer.SendImageLikedFunc = func(ctx context.Context, db *gorm.DB, event *dto.ImageLikedEvent) error {
		sentEvent = event
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1})

	mockDB.ExpectBegin()
	mockDB.ExpectCommit()

	err := u.Unlike(ctx, dto.UnlikeImageRequest{ImageID: 100})

	require.Nil(t, err)
	require.NotNil(t, sentEvent)
	require.Equal(t, int64(100), sentEvent.ImageID)
	require.Equal(t, -1, sentEvent.Count)
}

func TestImageUsecaseImpl_Unlike_Success_MultipleRowsRemoved(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	likeRepository := &mock.LikeRepositoryMock{}
	imageProducer := &mock.ImageProducerMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:             gormDB,
		LikeRepository: likeRepository,
		ImageProducer:  imageProducer,
	}

	// Rows accumulated before the active-edge unique index existed.
	likeRepository.DeleteByUserIDAndImageIDFunc = func(ctx context.Context, db *gorm.DB, userID int64, imageID int64) (int64, error) {
		return 3, nil
	}

	var sentEvent *dto.ImageLikedEvent
	imageProducer.SendImageLikedFunc = func(ctx context.Context, db *gorm.DB, event *dto.ImageLikedEvent) error {
		sentEvent = event
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1})

	mockDB.ExpectBegin()
	mockDB.ExpectCommit()

	err := u.Unlike(ctx, dto.UnlikeImageRequest{ImageID: 100})

	require.Nil(t, err)
	require.NotNil(t, sentEvent)
	require.Equal(t, -3, sentEvent.Count)
}

func TestImageUsecaseImpl_Unlike_Fail_ValidateStruct(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	u := &imageusecase.ImageUsecaseImpl{DB: gormDB}

	err := u.Unlike(context.Background(), dto.UnlikeImageRequest{ImageID: 0})

	require.NotNil(t, err)
}

func TestImageUsecaseImpl_Unlike_Fail_NotLiked(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	likeRepository := &mock.LikeRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:             gormDB,
		LikeRepository: likeRepository,
		ImageProducer:  &mock.ImageProducerMock{},
	}

	likeRepository.DeleteByUserIDAndImageIDFunc = func(ctx context.Context, db *gorm.DB, userID int64, imageID int64) (int64, error) {
		return 0, nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1})

	mockDB.ExpectBegin()
	mockDB.ExpectRollback()

	err := u.Unlike(ctx, dto.UnlikeImageRequest{ImageID: 100})

	require.NotNil(t, err)
	require.Equal(t, 404, errkit.GetHTTPError(err).HTTPCode)
}

func TestImageUsecaseImpl_Unlike_Fail_DeleteRepository(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	likeRepository := &mock.LikeRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:             gormDB,
		LikeRepository: likeRepository,
		ImageProducer:  &mock.ImageProducerMock{},
	}

	likeRepository.DeleteByUserIDAndImageIDFunc = func(ctx context.Context, db *gorm.DB, userID int64, imageID int64) (int64, error) {
		return 0, assert.AnError
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1})

	mockDB.ExpectBegin()
	mockDB.ExpectRollback()

	err := u.Unlike(ctx, dto.UnlikeImageRequest{ImageID: 100})

	require.ErrorIs(t, err, assert.AnError)
}

func TestImageUsecaseImpl_UpdateImageComment_Success(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	commentRepository := &mock.CommentRepositoryMock{}
	imageProducer := &mock.ImageProducerMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                gormDB,
		CommentRepository: commentRepository,
		ImageProducer:     imageProducer,
	}

	commentRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, comment *entity.Comment, id int64) error {
		require.Equal(t, int64(30), id)
		*comment = entity.Comment{ID: 30, UserID: 1, ImageID: 100}
		return nil
	}

	var updatedText string
	commentRepository.UpdateCommentByIDFunc = func(ctx context.Context, db *gorm.DB, id int64, text string) error {
		require.Equal(t, int64(30), id)
		updatedText = text
		return nil
	}

	var mentionEvent *dto.MentionSyncEvent
	imageProducer.SendMentionSyncFunc = func(ctx context.Context, db *gorm.DB, event *dto.MentionSyncEvent) error {
		mentionEvent = event
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1})

	mockDB.ExpectBegin()
	mockDB.ExpectCommit()

	err := u.UpdateImageComment(ctx, dto.UpdateImageCommentRequest{
		ImageID:   100,
		CommentID: 30,
		Comment:   "edited, thanks @bob",
	})

	require.Nil(t, err)
	require.Equal(t, "edited, thanks @bob", updatedText)
	require.NotNil(t, mentionEvent)
	require.Equal(t, entity.NotificationSourceComment, mentionEvent.SourceType)
	require.Equal(t, int64(30), mentionEvent.SourceID)
}

func TestImageUsecaseImpl_UpdateImageComment_Fail_NotOwner(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	commentRepository := &mock.CommentRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                gormDB,
		CommentRepository: commentRepository,
	}

	commentRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, comment *entity.Comment, id int64) error {
		*comment = entity.Comment{ID: 30, UserID: 2, ImageID: 100}
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1})

	err := u.UpdateImageComment(ctx, dto.UpdateImageCommentRequest{
		ImageID:   100,
		CommentID: 30,
		Comment:   "edited",
	})

	require.NotNil(t, err)
	require.Equal(t, 403, errkit.GetHTTPError(err).HTTPCode)
}

func TestImageUsecaseImpl_UpdateImageComment_Fail_CommentNotOnImage(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	commentRepository := &mock.CommentRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                gormDB,
		CommentRepository: commentRepository,
	}

	commentRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, comment *entity.Comment, id int64) error {
		*comment = entity.Comment{ID: 30, UserID: 1, ImageID: 999}
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1})

	err := u.UpdateImageComment(ctx, dto.UpdateImageCommentRequest{
		ImageID:   100,
		CommentID: 30,
		Comment:   "edited",
	})

	require.NotNil(t, err)
	require.Equal(t, 404, errkit.GetHTTPError(err).HTTPCode)
}

func TestImageUsecaseImpl_UpdateImage_Success(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}
	imageProducer := &mock.ImageProducerMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:              gormDB,
		ImageRepository: imageRepository,
		ImageProducer:   imageProducer,
		HashtagUsecase:  &mock.HashtagUsecaseMock{},
	}
	imageProducer.SendMentionSyncFunc = func(ctx context.Context, db *gorm.DB, event *dto.MentionSyncEvent) error {
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		require.Equal(t, int64(5), id)
		*image = entity.Image{ID: 5, UserID: 7}
		return nil
	}
	var gotCaption string
	imageRepository.UpdateCaptionByIDFunc = func(ctx context.Context, db *gorm.DB, id int64, caption string) error {
		require.Equal(t, int64(5), id)
		gotCaption = caption
		return nil
	}

	var synced dto.SyncImageHashtagsRequest
	hashtagUsecase := &mock.HashtagUsecaseMock{
		SyncImageHashtagsFunc: func(ctx context.Context, db *gorm.DB, req dto.SyncImageHashtagsRequest) error {
			require.NotNil(t, db)
			synced = req
			return nil
		},
	}
	u.HashtagUsecase = hashtagUsecase

	mockDB.ExpectBegin()
	mockDB.ExpectCommit()

	err := u.UpdateImage(ctx, dto.UpdateImageRequest{ID: 5, Caption: "new caption #sunset"})

	require.Nil(t, err)
	require.Equal(t, "new caption #sunset", gotCaption)
	require.Equal(t, dto.SyncImageHashtagsRequest{ImageID: 5, Caption: "new caption #sunset"}, synced)
}

func TestImageUsecaseImpl_UpdateImage_Fail_ValidateStruct(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	u := &imageusecase.ImageUsecaseImpl{
		DB:              gormDB,
		ImageRepository: &mock.ImageRepositoryMock{},
	}

	err := u.UpdateImage(context.Background(), dto.UpdateImageRequest{ID: 5, Caption: ""})

	require.NotNil(t, err)
}

func TestImageUsecaseImpl_UpdateImage_Fail_NotOwner(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:              gormDB,
		ImageRepository: imageRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		*image = entity.Image{ID: 5, UserID: 99}
		return nil
	}

	err := u.UpdateImage(ctx, dto.UpdateImageRequest{ID: 5, Caption: "x"})

	require.NotNil(t, err)
	require.Equal(t, 403, errkit.GetHTTPError(err).HTTPCode)
}

func TestImageUsecaseImpl_UpdateImage_Fail_FindByID(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:              gormDB,
		ImageRepository: imageRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		return assert.AnError
	}

	err := u.UpdateImage(ctx, dto.UpdateImageRequest{ID: 5, Caption: "x"})

	require.ErrorIs(t, err, assert.AnError)
}

func TestImageUsecaseImpl_PresignUpload_Success(t *testing.T) {
	cfg := config.NewConfig()
	s3Client := &mock.S3ClientMock{}

	u := &imageusecase.ImageUsecaseImpl{
		Cfg:      cfg,
		S3Client: s3Client,
	}

	// ------------------------------------------------------- //

	req := &dto.PresignUploadImageRequest{
		Filename:    "image.png",
		ContentType: "image/png",
	}

	var got dto.S3PresignUploadRequest
	s3Client.PresignUploadImageFunc = func(ctx context.Context, req dto.S3PresignUploadRequest) (dto.S3PresignUploadResponse, error) {
		got = req
		return dto.S3PresignUploadResponse{UploadURL: "http://presigned.url", Key: req.Key}, nil
	}

	// ------------------------------------------------------- //

	ctx := context.Background()
	ctx = ctxuserauth.Set(ctx, &dto.UserAuth{ID: 1, Username: "user1"})

	res, err := u.PresignUpload(ctx, *req)

	// ------------------------------------------------------- //

	require.Nil(t, err)
	require.Equal(t, "image/png", got.ContentType)
	require.NotEmpty(t, got.Key)
	require.Equal(t, "http://presigned.url", res.UploadURL)
	require.Equal(t, got.Key, res.Key)
	require.Contains(t, res.URL, got.Key)
}

func TestImageUsecaseImpl_PresignUpload_Fail_ValidateStruct(t *testing.T) {
	cfg := config.NewConfig()
	u := &imageusecase.ImageUsecaseImpl{
		Cfg: cfg,
	}

	req := &dto.PresignUploadImageRequest{} // invalid request

	res, err := u.PresignUpload(context.Background(), *req)

	require.Equal(t, dto.PresignUploadImageResponse{}, res)
	require.NotNil(t, err)
	var verrs validator.ValidationErrors
	require.ErrorAs(t, err, &verrs)
}

func TestImageUsecaseImpl_PresignUpload_Fail_Presign(t *testing.T) {
	cfg := config.NewConfig()
	s3Client := &mock.S3ClientMock{}

	u := &imageusecase.ImageUsecaseImpl{
		Cfg:      cfg,
		S3Client: s3Client,
	}

	req := &dto.PresignUploadImageRequest{
		Filename:    "image.png",
		ContentType: "image/png",
	}

	s3Client.PresignUploadImageFunc = func(ctx context.Context, req dto.S3PresignUploadRequest) (dto.S3PresignUploadResponse, error) {
		return dto.S3PresignUploadResponse{}, assert.AnError
	}

	ctx := context.Background()
	ctx = ctxuserauth.Set(ctx, &dto.UserAuth{ID: 1, Username: "user1"})

	res, err := u.PresignUpload(ctx, *req)

	require.Equal(t, dto.PresignUploadImageResponse{}, res)
	require.NotNil(t, err)
	require.ErrorIs(t, err, assert.AnError)
}

func TestImageUsecaseImpl_ConfirmUpload_Success(t *testing.T) {
	cfg := config.NewConfig()
	gormDB, mockDB := newFakeDB(t)
	ImageRepository := &mock.ImageRepositoryMock{}
	ImageProducer := &mock.ImageProducerMock{}
	S3Client := &mock.S3ClientMock{}

	u := &imageusecase.ImageUsecaseImpl{
		Cfg:             cfg,
		DB:              gormDB,
		ImageRepository: ImageRepository,
		ImageProducer:   ImageProducer,
		S3Client:        S3Client,
		HashtagUsecase: &mock.HashtagUsecaseMock{
			SyncImageHashtagsFunc: func(ctx context.Context, db *gorm.DB, req dto.SyncImageHashtagsRequest) error {
				return nil
			},
		},
	}

	// ------------------------------------------------------- //

	req := &dto.ConfirmUploadImageRequest{
		Key:     "user1/123_image.png",
		Caption: "my caption",
	}

	S3Client.ObjectExistsFunc = func(ctx context.Context, req dto.S3ObjectExistsRequest) (dto.S3ObjectExistsResponse, error) {
		return dto.S3ObjectExistsResponse{Exists: true}, nil
	}

	ImageRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.Image) error {
		entityMoqParam.ID = 100
		return nil
	}

	ImageProducer.SendImageUploadedFunc = func(ctx context.Context, db *gorm.DB, event *dto.ImageUploadedEvent) error {
		return nil
	}
	ImageProducer.SendMentionSyncFunc = func(ctx context.Context, db *gorm.DB, event *dto.MentionSyncEvent) error {
		return nil
	}

	// ------------------------------------------------------- //

	ctx := context.Background()
	ctx = ctxuserauth.Set(ctx, &dto.UserAuth{ID: 1, Username: "user1"})

	mockDB.ExpectBegin()
	mockDB.ExpectCommit()

	res, err := u.ConfirmUpload(ctx, *req)

	// ------------------------------------------------------- //

	expected := dto.ImageResponse{
		ID:        100,
		UserID:    1,
		Caption:   "my caption",
		URL:       cfg.GetAWSBaseEndpoint() + "/image/" + req.Key,
		CreatedAt: time.Time{},
		UpdatedAt: time.Time{},
	}

	require.Equal(t, expected, res)
	require.Nil(t, err)
}

func TestImageUsecaseImpl_ConfirmUpload_Fail_ValidateStruct(t *testing.T) {
	cfg := config.NewConfig()
	gormDB, _ := newFakeDB(t)
	u := &imageusecase.ImageUsecaseImpl{
		Cfg: cfg,
		DB:  gormDB,
	}

	req := &dto.ConfirmUploadImageRequest{} // invalid request

	res, err := u.ConfirmUpload(context.Background(), *req)

	require.Equal(t, dto.ImageResponse{}, res)
	require.NotNil(t, err)
	var verrs validator.ValidationErrors
	require.ErrorAs(t, err, &verrs)
}

func TestImageUsecaseImpl_ConfirmUpload_Fail_ObjectMissing(t *testing.T) {
	cfg := config.NewConfig()
	gormDB, _ := newFakeDB(t)
	S3Client := &mock.S3ClientMock{}

	u := &imageusecase.ImageUsecaseImpl{
		Cfg:      cfg,
		DB:       gormDB,
		S3Client: S3Client,
	}

	req := &dto.ConfirmUploadImageRequest{Key: "user1/123_image.png"}

	S3Client.ObjectExistsFunc = func(ctx context.Context, req dto.S3ObjectExistsRequest) (dto.S3ObjectExistsResponse, error) {
		return dto.S3ObjectExistsResponse{Exists: false}, nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1, Username: "user1"})

	res, err := u.ConfirmUpload(ctx, *req)

	require.Equal(t, dto.ImageResponse{}, res)
	require.NotNil(t, err)
}

func TestImageUsecaseImpl_ConfirmUpload_Fail_ObjectExists(t *testing.T) {
	cfg := config.NewConfig()
	gormDB, _ := newFakeDB(t)
	S3Client := &mock.S3ClientMock{}

	u := &imageusecase.ImageUsecaseImpl{
		Cfg:      cfg,
		DB:       gormDB,
		S3Client: S3Client,
	}

	req := &dto.ConfirmUploadImageRequest{Key: "user1/123_image.png"}

	S3Client.ObjectExistsFunc = func(ctx context.Context, req dto.S3ObjectExistsRequest) (dto.S3ObjectExistsResponse, error) {
		return dto.S3ObjectExistsResponse{}, assert.AnError
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1, Username: "user1"})

	res, err := u.ConfirmUpload(ctx, *req)

	require.Equal(t, dto.ImageResponse{}, res)
	require.NotNil(t, err)
	require.ErrorIs(t, err, assert.AnError)
}

func TestImageUsecaseImpl_ConfirmUpload_Fail_Create(t *testing.T) {
	cfg := config.NewConfig()
	gormDB, mockDB := newFakeDB(t)
	ImageRepository := &mock.ImageRepositoryMock{}
	S3Client := &mock.S3ClientMock{}

	u := &imageusecase.ImageUsecaseImpl{
		Cfg:             cfg,
		DB:              gormDB,
		ImageRepository: ImageRepository,
		S3Client:        S3Client,
	}

	req := &dto.ConfirmUploadImageRequest{Key: "user1/123_image.png"}

	S3Client.ObjectExistsFunc = func(ctx context.Context, req dto.S3ObjectExistsRequest) (dto.S3ObjectExistsResponse, error) {
		return dto.S3ObjectExistsResponse{Exists: true}, nil
	}

	ImageRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.Image) error {
		return assert.AnError
	}

	ctx := context.Background()
	ctx = ctxuserauth.Set(ctx, &dto.UserAuth{ID: 1, Username: "user1"})

	mockDB.ExpectBegin()
	mockDB.ExpectRollback()

	res, err := u.ConfirmUpload(ctx, *req)

	require.Equal(t, dto.ImageResponse{}, res)
	require.NotNil(t, err)
	require.ErrorIs(t, err, assert.AnError)
}

func TestImageUsecaseImpl_ConfirmUpload_Fail_Send(t *testing.T) {
	cfg := config.NewConfig()
	gormDB, mockDB := newFakeDB(t)
	ImageRepository := &mock.ImageRepositoryMock{}
	ImageProducer := &mock.ImageProducerMock{}
	S3Client := &mock.S3ClientMock{}

	u := &imageusecase.ImageUsecaseImpl{
		Cfg:             cfg,
		DB:              gormDB,
		ImageRepository: ImageRepository,
		ImageProducer:   ImageProducer,
		S3Client:        S3Client,
		HashtagUsecase: &mock.HashtagUsecaseMock{
			SyncImageHashtagsFunc: func(ctx context.Context, db *gorm.DB, req dto.SyncImageHashtagsRequest) error {
				return nil
			},
		},
	}

	req := &dto.ConfirmUploadImageRequest{Key: "user1/123_image.png"}

	S3Client.ObjectExistsFunc = func(ctx context.Context, req dto.S3ObjectExistsRequest) (dto.S3ObjectExistsResponse, error) {
		return dto.S3ObjectExistsResponse{Exists: true}, nil
	}

	ImageRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.Image) error {
		return nil
	}

	ImageProducer.SendImageUploadedFunc = func(ctx context.Context, db *gorm.DB, event *dto.ImageUploadedEvent) error {
		return assert.AnError
	}

	ctx := context.Background()
	ctx = ctxuserauth.Set(ctx, &dto.UserAuth{ID: 1, Username: "user1"})

	mockDB.ExpectBegin()
	mockDB.ExpectRollback()

	res, err := u.ConfirmUpload(ctx, *req)

	require.Equal(t, dto.ImageResponse{}, res)
	require.NotNil(t, err)
	require.ErrorIs(t, err, assert.AnError)
}

func TestImageUsecaseImpl_ConfirmUpload_RejectsKeyNotOwnedByCaller(t *testing.T) {
	cfg := config.NewConfig()
	s3Client := &mock.S3ClientMock{}

	u := &imageusecase.ImageUsecaseImpl{Cfg: cfg, S3Client: s3Client}

	s3Client.ObjectExistsFunc = func(ctx context.Context, req dto.S3ObjectExistsRequest) (dto.S3ObjectExistsResponse, error) {
		return dto.S3ObjectExistsResponse{Exists: true}, nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1, Username: "user1"})
	_, err := u.ConfirmUpload(ctx, dto.ConfirmUploadImageRequest{Key: "user2/1700000000_photo.png"})

	require.Error(t, err)
	assert.Equal(t, http.StatusForbidden, errkit.GetHTTPError(err).HTTPCode)
}

func TestImageUsecaseImpl_PresignUpload_RejectsNonImageContentType(t *testing.T) {
	cfg := config.NewConfig()
	u := &imageusecase.ImageUsecaseImpl{Cfg: cfg, S3Client: &mock.S3ClientMock{}}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1, Username: "user1"})
	_, err := u.PresignUpload(ctx, dto.PresignUploadImageRequest{
		Filename:    "evil.html",
		ContentType: "text/html",
	})

	require.Error(t, err)
	assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestImageUsecaseImpl_ConfirmUpload_RejectsOversizedObject(t *testing.T) {
	cfg := config.NewConfig()
	cfg.SetImageMaxUploadBytes(1024)
	s3Client := &mock.S3ClientMock{}

	u := &imageusecase.ImageUsecaseImpl{Cfg: cfg, S3Client: s3Client}
	s3Client.ObjectExistsFunc = func(ctx context.Context, req dto.S3ObjectExistsRequest) (dto.S3ObjectExistsResponse, error) {
		return dto.S3ObjectExistsResponse{Exists: true, Size: 4096}, nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1, Username: "user1"})
	_, err := u.ConfirmUpload(ctx, dto.ConfirmUploadImageRequest{Key: "user1/1700000000_photo.png"})

	require.Error(t, err)
	assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestImageUsecaseImpl_ConfirmUpload_RejectsKeyUnderPrefixShapedUsername(t *testing.T) {
	cfg := config.NewConfig()
	s3Client := &mock.S3ClientMock{}

	u := &imageusecase.ImageUsecaseImpl{Cfg: cfg, S3Client: s3Client}

	s3Client.ObjectExistsFunc = func(ctx context.Context, req dto.S3ObjectExistsRequest) (dto.S3ObjectExistsResponse, error) {
		return dto.S3ObjectExistsResponse{Exists: true}, nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1, Username: "vic"})
	_, err := u.ConfirmUpload(ctx, dto.ConfirmUploadImageRequest{Key: "victim/1700000000_photo.png"})

	require.Error(t, err)
	assert.Equal(t, http.StatusForbidden, errkit.GetHTTPError(err).HTTPCode)
}

func TestImageUsecaseImpl_ConfirmUpload_RejectsDotSegmentKey(t *testing.T) {
	cfg := config.NewConfig()
	s3Client := &mock.S3ClientMock{}

	u := &imageusecase.ImageUsecaseImpl{Cfg: cfg, S3Client: s3Client}

	s3Client.ObjectExistsFunc = func(ctx context.Context, req dto.S3ObjectExistsRequest) (dto.S3ObjectExistsResponse, error) {
		return dto.S3ObjectExistsResponse{Exists: true}, nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1, Username: "user1"})
	_, err := u.ConfirmUpload(ctx, dto.ConfirmUploadImageRequest{Key: "user1/../user2/1700000000_photo.png"})

	require.Error(t, err)
	assert.Equal(t, http.StatusForbidden, errkit.GetHTTPError(err).HTTPCode)
}

func TestImageUsecaseImpl_ConfirmUpload_ReturnsExistingImageOnDuplicateKey(t *testing.T) {
	cfg := config.NewConfig()
	gormDB, mockDB := newFakeDB(t)
	ImageRepository := &mock.ImageRepositoryMock{}
	ImageProducer := &mock.ImageProducerMock{}
	S3Client := &mock.S3ClientMock{}

	u := &imageusecase.ImageUsecaseImpl{
		Cfg:             cfg,
		DB:              gormDB,
		ImageRepository: ImageRepository,
		ImageProducer:   ImageProducer,
		S3Client:        S3Client,
		HashtagUsecase: &mock.HashtagUsecaseMock{
			SyncImageHashtagsFunc: func(ctx context.Context, db *gorm.DB, req dto.SyncImageHashtagsRequest) error {
				return nil
			},
		},
	}

	// ------------------------------------------------------- //

	req := &dto.ConfirmUploadImageRequest{
		Key:     "user1/123_image.png",
		Caption: "my caption",
	}
	url := cfg.GetAWSBaseEndpoint() + "/image/" + req.Key

	S3Client.ObjectExistsFunc = func(ctx context.Context, req dto.S3ObjectExistsRequest) (dto.S3ObjectExistsResponse, error) {
		return dto.S3ObjectExistsResponse{Exists: true}, nil
	}

	ImageRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.Image) error {
		return gorm.ErrDuplicatedKey
	}

	ImageProducer.SendImageUploadedFunc = func(ctx context.Context, db *gorm.DB, event *dto.ImageUploadedEvent) error {
		t.Error("upload event must not be emitted for a repeat confirm")
		return nil
	}

	// ------------------------------------------------------- //

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1, Username: "user1"})

	mockDB.ExpectBegin()
	mockDB.ExpectRollback()
	mockDB.ExpectQuery(`SELECT \* FROM "images" WHERE .*url = \$1.*`).
		WithArgs(url, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "url"}).AddRow(100, 1, url))

	res, err := u.ConfirmUpload(ctx, *req)

	// ------------------------------------------------------- //

	require.NoError(t, err)
	require.Equal(t, int64(100), res.ID)
	require.Equal(t, url, res.URL)
}

func TestImageUsecaseImpl_ConfirmUpload_RejectsOverlongCaption(t *testing.T) {
	cfg := config.NewConfig()
	u := &imageusecase.ImageUsecaseImpl{Cfg: cfg}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1, Username: "user1"})
	_, err := u.ConfirmUpload(ctx, dto.ConfirmUploadImageRequest{
		Key:     "user1/123_image.png",
		Caption: strings.Repeat("a", 2201),
	})

	require.Error(t, err)
	assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestImageUsecaseImpl_PresignUpload_RejectsDeclaredSizeOverCap(t *testing.T) {
	cfg := config.NewConfig()
	cfg.SetImageMaxUploadBytes(1024)
	s3Client := &mock.S3ClientMock{}

	u := &imageusecase.ImageUsecaseImpl{Cfg: cfg, S3Client: s3Client}

	s3Client.PresignUploadImageFunc = func(ctx context.Context, req dto.S3PresignUploadRequest) (dto.S3PresignUploadResponse, error) {
		t.Error("presign must not run for an over-cap declared size")
		return dto.S3PresignUploadResponse{}, nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1, Username: "user1"})
	_, err := u.PresignUpload(ctx, dto.PresignUploadImageRequest{
		Filename:    "photo.png",
		ContentType: "image/png",
		Size:        4096,
	})

	require.Error(t, err)
	assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestImageUsecaseImpl_PresignUpload_SignsDeclaredSize(t *testing.T) {
	cfg := config.NewConfig()
	s3Client := &mock.S3ClientMock{}

	u := &imageusecase.ImageUsecaseImpl{Cfg: cfg, S3Client: s3Client}

	var got dto.S3PresignUploadRequest
	s3Client.PresignUploadImageFunc = func(ctx context.Context, req dto.S3PresignUploadRequest) (dto.S3PresignUploadResponse, error) {
		got = req
		return dto.S3PresignUploadResponse{UploadURL: "http://presigned.url", Key: req.Key}, nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1, Username: "user1"})
	_, err := u.PresignUpload(ctx, dto.PresignUploadImageRequest{
		Filename:    "photo.png",
		ContentType: "image/png",
		Size:        1234,
	})

	require.NoError(t, err)
	require.Equal(t, int64(1234), got.ContentLength)
}

func TestImageUsecaseImpl_PresignUpload_SanitisesFilename(t *testing.T) {
	cfg := config.NewConfig()
	s3Client := &mock.S3ClientMock{}

	u := &imageusecase.ImageUsecaseImpl{Cfg: cfg, S3Client: s3Client}

	var got dto.S3PresignUploadRequest
	s3Client.PresignUploadImageFunc = func(ctx context.Context, req dto.S3PresignUploadRequest) (dto.S3PresignUploadResponse, error) {
		got = req
		return dto.S3PresignUploadResponse{UploadURL: "http://presigned.url", Key: req.Key}, nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1, Username: "user1"})
	_, err := u.PresignUpload(ctx, dto.PresignUploadImageRequest{
		Filename:    "../../other_user/secret.png",
		ContentType: "image/png",
	})

	require.NoError(t, err)
	require.Equal(t, "user1", strings.Split(got.Key, "/")[0])
	require.Equal(t, 2, len(strings.Split(got.Key, "/")))
	require.NotContains(t, got.Key, "..")
}
