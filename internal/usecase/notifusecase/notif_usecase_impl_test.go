package notifusecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/internal/mock"
	"github.com/Hidayathamir/karcisdotcom/internal/usecase/notifusecase"
	"github.com/Hidayathamir/karcisdotcom/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/karcisdotcom/pkg/errkit"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestNotifUsecaseImpl_List_Success(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	notificationRepository := &mock.NotificationRepositoryMock{}
	userRepository := &mock.UserRepositoryMock{}
	u := &notifusecase.NotifUsecaseImpl{
		DB:                     gormDB,
		NotificationRepository: notificationRepository,
		UserRepository:         userRepository,
	}
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	notificationRepository.FindByUserIDFunc = func(ctx context.Context, db *gorm.DB, list *entity.NotificationList, userID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		require.Equal(t, int64(7), userID)
		*list = entity.NotificationList{
			{ID: 2, UserID: 7, ActorID: 4, Type: entity.NotificationTypeLike, ImageID: 10, CreatedAt: base.Add(time.Hour)},
			{ID: 1, UserID: 7, ActorID: 5, Type: entity.NotificationTypeFollow, CreatedAt: base},
		}
		return nil
	}
	userRepository.FindByIDsFunc = func(ctx context.Context, db *gorm.DB, userList *entity.UserList, ids []int64) error {
		require.ElementsMatch(t, []int64{4, 5}, ids)
		*userList = entity.UserList{
			{ID: 5, Name: "Bob"},
			{ID: 4, Name: "Alice"},
		}
		return nil
	}
	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})
	res, err := u.List(ctx, dto.NotificationsRequest{})
	require.Nil(t, err)
	require.Len(t, res.Data, 2)
	require.Equal(t, "Alice", res.Data[0].ActorName)
	require.Equal(t, entity.NotificationTypeLike, res.Data[0].Type)
	require.Equal(t, "Bob", res.Data[1].ActorName)
}

func TestNotifUsecaseImpl_MarkRead_NotFound(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	notificationRepository := &mock.NotificationRepositoryMock{}
	u := &notifusecase.NotifUsecaseImpl{
		DB:                     gormDB,
		NotificationRepository: notificationRepository,
	}
	notificationRepository.MarkReadByIDFunc = func(ctx context.Context, db *gorm.DB, userID int64, notificationID int64) (int64, error) {
		require.Equal(t, int64(7), userID)
		require.Equal(t, int64(99), notificationID)
		return 0, nil
	}
	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})
	err := u.MarkRead(ctx, dto.MarkNotificationReadRequest{NotificationID: 99})
	require.NotNil(t, err)
}

func TestNotifUsecaseImpl_MarkRead_Success(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	notificationRepository := &mock.NotificationRepositoryMock{}
	u := &notifusecase.NotifUsecaseImpl{
		DB:                     gormDB,
		NotificationRepository: notificationRepository,
	}
	notificationRepository.MarkReadByIDFunc = func(ctx context.Context, db *gorm.DB, userID int64, notificationID int64) (int64, error) {
		return 1, nil
	}
	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})
	err := u.MarkRead(ctx, dto.MarkNotificationReadRequest{NotificationID: 1})
	require.Nil(t, err)
}

func TestNotifUsecaseImpl_SyncMentions_AddsAndRemoves(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	notificationRepository := &mock.NotificationRepositoryMock{}
	userRepository := &mock.UserRepositoryMock{}
	publisher := &mock.NotificationPublisherMock{}

	u := &notifusecase.NotifUsecaseImpl{
		DB:                     gormDB,
		NotificationRepository: notificationRepository,
		UserRepository:         userRepository,
		NotificationPublisher:  publisher,
	}

	notificationRepository.FindMentionedUserIDsBySourceFunc = func(ctx context.Context, db *gorm.DB, sourceType string, sourceID int64) ([]int64, error) {
		require.Equal(t, entity.NotificationSourceComment, sourceType)
		require.Equal(t, int64(20), sourceID)
		return []int64{3}, nil
	}

	var keptUserIDs []int64
	notificationRepository.DeleteMentionsExceptUsersFunc = func(ctx context.Context, db *gorm.DB, sourceType string, sourceID int64, keepUserIDs []int64) error {
		keptUserIDs = keepUserIDs
		return nil
	}

	userRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		require.Equal(t, int64(7), id)
		*user = entity.User{ID: 7, Name: "Actor"}
		return nil
	}

	createdAt := time.Now()
	var created *entity.Notification
	notificationRepository.CreateMentionIfAbsentFunc = func(ctx context.Context, db *gorm.DB, notification *entity.Notification) (bool, error) {
		created = notification
		notification.ID = 99
		notification.CreatedAt = createdAt
		return true, nil
	}

	var publishedUserID int64
	var published dto.NotificationResponse
	publisher.PublishFunc = func(ctx context.Context, userID int64, notification dto.NotificationResponse) error {
		publishedUserID = userID
		published = notification
		return nil
	}

	err := u.SyncMentions(context.Background(), dto.SyncNotificationMentionsRequest{
		SourceType: entity.NotificationSourceComment,
		SourceID:   20,
		ActorID:    7,
		ImageID:    9,
		UserIDs:    []int64{2, 2, 2},
	})

	require.Nil(t, err)
	require.Equal(t, []int64{2}, keptUserIDs)
	require.NotNil(t, created)
	require.Equal(t, entity.Notification{
		ID:         99,
		UserID:     2,
		ActorID:    7,
		Type:       entity.NotificationTypeMention,
		ImageID:    9,
		SourceType: entity.NotificationSourceComment,
		SourceID:   20,
		CreatedAt:  createdAt,
	}, *created)
	require.Equal(t, int64(2), publishedUserID)
	require.Equal(t, int64(99), published.ID)
	require.Equal(t, "Actor", published.ActorName)
	require.Equal(t, entity.NotificationTypeMention, published.Type)
	require.Equal(t, int64(9), published.ImageID)
	require.Len(t, notificationRepository.CreateMentionIfAbsentCalls(), 1)
	require.Len(t, publisher.PublishCalls(), 1)
}

func TestNotifUsecaseImpl_SyncMentions_RemovesOnly(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	notificationRepository := &mock.NotificationRepositoryMock{}
	userRepository := &mock.UserRepositoryMock{}
	publisher := &mock.NotificationPublisherMock{}

	u := &notifusecase.NotifUsecaseImpl{
		DB:                     gormDB,
		NotificationRepository: notificationRepository,
		UserRepository:         userRepository,
		NotificationPublisher:  publisher,
	}

	notificationRepository.FindMentionedUserIDsBySourceFunc = func(ctx context.Context, db *gorm.DB, sourceType string, sourceID int64) ([]int64, error) {
		return []int64{2, 3}, nil
	}

	var keptUserIDs []int64
	var deleteCalled bool
	notificationRepository.DeleteMentionsExceptUsersFunc = func(ctx context.Context, db *gorm.DB, sourceType string, sourceID int64, keepUserIDs []int64) error {
		deleteCalled = true
		keptUserIDs = keepUserIDs
		return nil
	}

	err := u.SyncMentions(context.Background(), dto.SyncNotificationMentionsRequest{
		SourceType: entity.NotificationSourceImage,
		SourceID:   10,
		ActorID:    7,
	})

	require.Nil(t, err)
	require.True(t, deleteCalled)
	require.Empty(t, keptUserIDs)
	require.Empty(t, notificationRepository.CreateMentionIfAbsentCalls())
	require.Empty(t, publisher.PublishCalls())
	require.Empty(t, userRepository.FindByIDCalls())
}

func TestNotifUsecaseImpl_SyncMentions_IgnoresSelf(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	notificationRepository := &mock.NotificationRepositoryMock{}

	u := &notifusecase.NotifUsecaseImpl{
		DB:                     gormDB,
		NotificationRepository: notificationRepository,
	}

	notificationRepository.FindMentionedUserIDsBySourceFunc = func(ctx context.Context, db *gorm.DB, sourceType string, sourceID int64) ([]int64, error) {
		return nil, nil
	}

	var keptUserIDs []int64
	notificationRepository.DeleteMentionsExceptUsersFunc = func(ctx context.Context, db *gorm.DB, sourceType string, sourceID int64, keepUserIDs []int64) error {
		keptUserIDs = keepUserIDs
		return nil
	}

	err := u.SyncMentions(context.Background(), dto.SyncNotificationMentionsRequest{
		SourceType: entity.NotificationSourceImage,
		SourceID:   10,
		ActorID:    7,
		UserIDs:    []int64{7, 7},
	})

	require.Nil(t, err)
	require.Empty(t, keptUserIDs)
	require.Empty(t, notificationRepository.CreateMentionIfAbsentCalls())
}

func TestNotifUsecaseImpl_SyncMentions_UnknownSourceType(t *testing.T) {
	u := &notifusecase.NotifUsecaseImpl{DB: &gorm.DB{}}

	err := u.SyncMentions(context.Background(), dto.SyncNotificationMentionsRequest{SourceType: "video", SourceID: 1})

	require.NotNil(t, err)
	require.Equal(t, 400, errkit.GetHTTPError(err).HTTPCode)
}
