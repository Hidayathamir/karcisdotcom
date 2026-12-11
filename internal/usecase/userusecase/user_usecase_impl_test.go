package userusecase_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/config"
	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/internal/mock"
	"github.com/Hidayathamir/karcisdotcom/internal/outbound/cache"
	"github.com/Hidayathamir/karcisdotcom/internal/outbound/email"
	"github.com/Hidayathamir/karcisdotcom/internal/outbound/messaging"
	"github.com/Hidayathamir/karcisdotcom/internal/outbound/repository"
	"github.com/Hidayathamir/karcisdotcom/internal/outbound/storage"
	"github.com/Hidayathamir/karcisdotcom/internal/usecase/notifusecase"
	"github.com/Hidayathamir/karcisdotcom/internal/usecase/userusecase"
	"github.com/Hidayathamir/karcisdotcom/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/karcisdotcom/pkg/errkit"
	"github.com/Hidayathamir/karcisdotcom/pkg/pagination"
	"github.com/go-playground/validator/v10"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func TestUserUsecaseImpl_BatchUpdateUserFollowStats_Success_FollowerCount(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	userStatRepository := &mock.UserStatRepositoryMock{}
	followRepository := &mock.FollowRepositoryMock{}

	u := &userusecase.UserUsecaseImpl{
		DB:                 gormDB,
		UserStatRepository: userStatRepository,
		FollowRepository:   followRepository,
	}

	userStatRepository.FindByUserIDFunc = func(ctx context.Context, db *gorm.DB, userStat *entity.UserStat, userID int64) error {
		require.Equal(t, int64(9), userID)
		// Stored follower count drifted to 1 while three follow edges exist.
		userStat.UserID = userID
		userStat.FollowerCount = 1
		return nil
	}

	followRepository.FindFollowersByFollowingIDFunc = func(ctx context.Context, db *gorm.DB, followList *entity.FollowList, followingID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		require.Equal(t, int64(9), followingID)
		*followList = entity.FollowList{{ID: 1}, {ID: 2}, {ID: 3}}
		return nil
	}

	incremented := 0
	userStatRepository.IncrementFollowerCountByIDFunc = func(ctx context.Context, db *gorm.DB, id int64, count int) error {
		incremented++
		require.Equal(t, int64(9), id)
		require.Equal(t, 2, count)
		return nil
	}

	err := u.BatchUpdateUserFollowStats(context.Background(), dto.BatchUpdateUserFollowStatsRequest{
		UserIncreaseFollowerFollowingCountList: dto.UserIncreaseFollowerFollowingCountList{
			{UserID: 9, FollowerCount: 5},
		},
	})

	require.Nil(t, err)
	require.Equal(t, 1, incremented)
}

func TestUserUsecaseImpl_BatchUpdateUserFollowStats_Success_FollowingCount(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	userStatRepository := &mock.UserStatRepositoryMock{}
	followRepository := &mock.FollowRepositoryMock{}

	u := &userusecase.UserUsecaseImpl{
		DB:                 gormDB,
		UserStatRepository: userStatRepository,
		FollowRepository:   followRepository,
	}

	userStatRepository.FindByUserIDFunc = func(ctx context.Context, db *gorm.DB, userStat *entity.UserStat, userID int64) error {
		userStat.UserID = userID
		return nil
	}

	followRepository.FindFollowingsByFollowerIDFunc = func(ctx context.Context, db *gorm.DB, followList *entity.FollowList, followerID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		require.Equal(t, int64(1), followerID)
		*followList = entity.FollowList{{ID: 1}, {ID: 2}}
		return nil
	}

	incremented := 0
	userStatRepository.IncrementFollowingCountByIDFunc = func(ctx context.Context, db *gorm.DB, id int64, count int) error {
		incremented++
		require.Equal(t, 2, count)
		return nil
	}

	err := u.BatchUpdateUserFollowStats(context.Background(), dto.BatchUpdateUserFollowStatsRequest{
		UserIncreaseFollowerFollowingCountList: dto.UserIncreaseFollowerFollowingCountList{
			{UserID: 1, FollowingCount: 1},
		},
	})

	require.Nil(t, err)
	require.Equal(t, 1, incremented)
}

func TestUserUsecaseImpl_BatchUpdateUserFollowStats_Success_AlreadyInSync(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	userStatRepository := &mock.UserStatRepositoryMock{}
	followRepository := &mock.FollowRepositoryMock{}

	u := &userusecase.UserUsecaseImpl{
		DB:                 gormDB,
		UserStatRepository: userStatRepository,
		FollowRepository:   followRepository,
	}

	userStatRepository.FindByUserIDFunc = func(ctx context.Context, db *gorm.DB, userStat *entity.UserStat, userID int64) error {
		userStat.FollowerCount = 2
		return nil
	}

	followRepository.FindFollowersByFollowingIDFunc = func(ctx context.Context, db *gorm.DB, followList *entity.FollowList, followingID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		*followList = entity.FollowList{{ID: 1}, {ID: 2}}
		return nil
	}

	// Replaying an event for already-correct counts must not touch the row.
	userStatRepository.IncrementFollowerCountByIDFunc = func(ctx context.Context, db *gorm.DB, id int64, count int) error {
		t.Fatal("stats should not be incremented when already in sync")
		return nil
	}

	err := u.BatchUpdateUserFollowStats(context.Background(), dto.BatchUpdateUserFollowStatsRequest{
		UserIncreaseFollowerFollowingCountList: dto.UserIncreaseFollowerFollowingCountList{
			{UserID: 9, FollowerCount: 1},
		},
	})

	require.Nil(t, err)
}

func TestUserUsecaseImpl_BatchUpdateUserFollowStats_Success_NoCount(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	userStatRepository := &mock.UserStatRepositoryMock{}

	u := &userusecase.UserUsecaseImpl{
		DB:                 gormDB,
		UserStatRepository: userStatRepository,
		FollowRepository:   &mock.FollowRepositoryMock{},
	}

	// No funcs on the mock: an entry without any count must not reach the DB.
	userStatRepository.FindByUserIDFunc = func(ctx context.Context, db *gorm.DB, userStat *entity.UserStat, userID int64) error {
		t.Fatal("no count to reconcile should skip the repository")
		return nil
	}

	err := u.BatchUpdateUserFollowStats(context.Background(), dto.BatchUpdateUserFollowStatsRequest{
		UserIncreaseFollowerFollowingCountList: dto.UserIncreaseFollowerFollowingCountList{
			{UserID: 9},
		},
	})

	require.Nil(t, err)
}

func TestUserUsecaseImpl_BatchUpdateUserFollowStats_Fail_FindByUserID(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	userStatRepository := &mock.UserStatRepositoryMock{}

	u := &userusecase.UserUsecaseImpl{
		DB:                 gormDB,
		UserStatRepository: userStatRepository,
		FollowRepository:   &mock.FollowRepositoryMock{},
	}

	userStatRepository.FindByUserIDFunc = func(ctx context.Context, db *gorm.DB, userStat *entity.UserStat, userID int64) error {
		return assert.AnError
	}

	err := u.BatchUpdateUserFollowStats(context.Background(), dto.BatchUpdateUserFollowStatsRequest{
		UserIncreaseFollowerFollowingCountList: dto.UserIncreaseFollowerFollowingCountList{
			{UserID: 9, FollowerCount: 1},
		},
	})

	require.ErrorIs(t, err, assert.AnError)
}

func TestUserUsecaseImpl_Create_Success(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	UserRepository := &mock.UserRepositoryMock{}
	EmailProducer := &mock.EmailProducerMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		UserRepository: UserRepository,
		EmailProducer:  EmailProducer,
		UserCache:      newUserCacheMock(t),
	}

	// ------------------------------------------------------- //

	req := &dto.RegisterUserRequest{
		Username: "user1",
		Password: "password1234",
		Name:     "name1",
		Email:    "user1@example.com",
	}

	UserRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User) error {
		entityMoqParam.ID = 7
		return nil
	}

	var sentEvent *dto.EmailVerificationEvent
	EmailProducer.SendVerificationEmailFunc = func(ctx context.Context, db *gorm.DB, event *dto.EmailVerificationEvent) error {
		sentEvent = event
		return nil
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectCommit()

	// ------------------------------------------------------- //

	res, err := u.Create(context.Background(), *req)

	// ------------------------------------------------------- //

	expected := dto.UserResponse{
		ID:        7,
		Username:  "user1",
		Name:      "name1",
		Email:     "user1@example.com",
		CreatedAt: time.Time{},
		UpdatedAt: time.Time{},
	}

	require.Nil(t, err)
	require.Equal(t, expected, res)

	require.NotNil(t, sentEvent)
	require.Equal(t, int64(7), sentEvent.UserID)
	require.Equal(t, "user1@example.com", sentEvent.Email)
	require.NotEmpty(t, sentEvent.Token)
}

func TestUserUsecaseImpl_Create_Fail_ValidateStruct(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	UserRepository := &mock.UserRepositoryMock{}
	EmailProducer := &mock.EmailProducerMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		UserRepository: UserRepository,
		EmailProducer:  EmailProducer,
		UserCache:      newUserCacheMock(t),
	}

	// ------------------------------------------------------- //

	req := &dto.RegisterUserRequest{
		Username: "",
		Password: "password1234",
		Name:     "name1",
		Email:    "not-an-email",
	}

	// ------------------------------------------------------- //

	res, err := u.Create(context.Background(), *req)

	// ------------------------------------------------------- //

	var expected dto.UserResponse

	require.Equal(t, expected, res)
	require.NotNil(t, err)
	var verrs validator.ValidationErrors
	require.ErrorAs(t, err, &verrs)
}

func TestUserUsecaseImpl_Create_Fail_Create(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	UserRepository := &mock.UserRepositoryMock{}
	EmailProducer := &mock.EmailProducerMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		UserRepository: UserRepository,
		EmailProducer:  EmailProducer,
		UserCache:      newUserCacheMock(t),
	}

	// ------------------------------------------------------- //

	req := &dto.RegisterUserRequest{
		Username: "user1",
		Password: "password1234",
		Name:     "name1",
		Email:    "user1@example.com",
	}

	UserRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User) error {
		return assert.AnError
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectRollback()

	// ------------------------------------------------------- //

	res, err := u.Create(context.Background(), *req)

	// ------------------------------------------------------- //

	var expected dto.UserResponse

	require.Equal(t, expected, res)
	require.NotNil(t, err)
	require.ErrorIs(t, err, assert.AnError)
}

// A taken username and a taken email must produce byte-identical responses:
// any difference is a free account-existence oracle for unauthenticated
// callers, and the raw driver text also leaks schema names.
func TestUserUsecaseImpl_Create_Fail_DuplicateKeyIsGenericConflict(t *testing.T) {
	driverMessages := map[string]string{
		"username": `duplicated key not allowed: ERROR: duplicate key value violates unique constraint "idx_users_username_active" (SQLSTATE 23505)`,
		"email":    `duplicated key not allowed: ERROR: duplicate key value violates unique constraint "idx_users_email" (SQLSTATE 23505)`,
	}

	var bodies []string

	for name, driverMessage := range driverMessages {
		t.Run(name, func(t *testing.T) {
			gormDB, sqlMockDB := newFakeDB(t)
			userRepository := &mock.UserRepositoryMock{}
			u := &userusecase.UserUsecaseImpl{
				DB:             gormDB,
				UserRepository: userRepository,
				EmailProducer:  &mock.EmailProducerMock{},
				UserCache:      newUserCacheMock(t),
			}

			req := &dto.RegisterUserRequest{
				Username: "user1",
				Password: "password1234",
				Name:     "name1",
				Email:    "user1@example.com",
			}

			// What the repository returns when a unique index rejects the row.
			userRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User) error {
				err := errkit.Wrap(gorm.ErrDuplicatedKey, driverMessage)
				err = errkit.SetCode(err, http.StatusConflict)
				return errkit.AddFuncName(err, "userusecase_test.TestUserUsecaseImpl_Create_Fail_DuplicateKeyIsGenericConflict")
			}

			sqlMockDB.ExpectBegin()
			sqlMockDB.ExpectRollback()

			res, err := u.Create(context.Background(), *req)

			require.Equal(t, dto.UserResponse{}, res)
			require.NotNil(t, err)

			httpErr := errkit.GetHTTPError(err)
			require.Equal(t, http.StatusConflict, httpErr.HTTPCode)
			require.NotContains(t, err.Error(), "idx_users")
			require.NotContains(t, err.Error(), "duplicate key")
			require.NotContains(t, err.Error(), "23505")

			bodies = append(bodies, httpErr.Error())
		})
	}

	require.Len(t, bodies, 2)
	require.Equal(t, bodies[0], bodies[1])
}

func TestUserUsecaseImpl_Create_Fail_SendVerificationEmail(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	UserRepository := &mock.UserRepositoryMock{}
	EmailProducer := &mock.EmailProducerMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		UserRepository: UserRepository,
		EmailProducer:  EmailProducer,
		UserCache:      newUserCacheMock(t),
	}

	// ------------------------------------------------------- //

	req := &dto.RegisterUserRequest{
		Username: "user1",
		Password: "password1234",
		Name:     "name1",
		Email:    "user1@example.com",
	}

	UserRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User) error {
		return nil
	}

	EmailProducer.SendVerificationEmailFunc = func(ctx context.Context, db *gorm.DB, event *dto.EmailVerificationEvent) error {
		return assert.AnError
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectRollback()

	// ------------------------------------------------------- //

	res, err := u.Create(context.Background(), *req)

	// ------------------------------------------------------- //

	var expected dto.UserResponse

	require.Equal(t, expected, res)
	require.NotNil(t, err)
	require.ErrorIs(t, err, assert.AnError)
}

func TestUserUsecaseImpl_Current_Success(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	UserRepository := &mock.UserRepositoryMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		UserRepository: UserRepository,
		UserCache:      newUserCacheMock(t),
	}

	// ------------------------------------------------------- //

	req := &dto.GetUserRequest{
		ID: 1,
	}

	u.UserCache = &mock.UserCacheMock{
		GetFunc: func(ctx context.Context, id int64) (*dto.UserAuth, error) {
			return nil, nil
		},
		SetFunc: func(ctx context.Context, userAuth *dto.UserAuth) error {
			return nil
		},
	}

	UserRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, id int64) error {
		return nil
	}

	// ------------------------------------------------------- //

	res, err := u.Current(context.Background(), *req)

	// ------------------------------------------------------- //

	expected := dto.UserResponse{}

	require.Equal(t, expected, res)
	require.Nil(t, err)
}

func TestUserUsecaseImpl_Current_Fail_ValidateStruct(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	UserRepository := &mock.UserRepositoryMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		UserRepository: UserRepository,
		UserCache:      newUserCacheMock(t),
	}

	// ------------------------------------------------------- //

	req := &dto.GetUserRequest{
		ID: 0,
	}

	UserRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, id int64) error {
		return nil
	}

	// ------------------------------------------------------- //

	res, err := u.Current(context.Background(), *req)

	// ------------------------------------------------------- //

	var expected dto.UserResponse

	require.Equal(t, expected, res)
	require.NotNil(t, err)
	var verrs validator.ValidationErrors
	require.ErrorAs(t, err, &verrs)
}

func TestUserUsecaseImpl_Current_Fail_FindByID(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	UserRepository := &mock.UserRepositoryMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		UserRepository: UserRepository,
		UserCache:      newUserCacheMock(t),
	}

	// ------------------------------------------------------- //

	req := &dto.GetUserRequest{
		ID: 1,
	}

	UserRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, id int64) error {
		return assert.AnError
	}

	// ------------------------------------------------------- //

	res, err := u.Current(context.Background(), *req)

	// ------------------------------------------------------- //

	var expected dto.UserResponse

	require.Equal(t, expected, res)
	require.NotNil(t, err)
	require.ErrorIs(t, err, assert.AnError)
}

func TestUserUsecaseImpl_Current_Success_BioFromCache(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	UserRepository := &mock.UserRepositoryMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		UserRepository: UserRepository,
		UserCache: &mock.UserCacheMock{
			GetFunc: func(ctx context.Context, id int64) (*dto.UserAuth, error) {
				return &dto.UserAuth{ID: id, Username: "user1", Bio: "cached bio"}, nil
			},
		},
	}

	req := &dto.GetUserRequest{ID: 1}

	findCalled := false
	UserRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, id int64) error {
		findCalled = true
		return nil
	}

	res, err := u.Current(context.Background(), *req)

	require.NoError(t, err)
	require.Equal(t, "cached bio", res.Bio)
	require.False(t, findCalled, "a cache hit must not hit the database")
}

func TestUserUsecaseImpl_Current_Success_AvatarFromCache(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	UserRepository := &mock.UserRepositoryMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		UserRepository: UserRepository,
		UserCache: &mock.UserCacheMock{
			GetFunc: func(ctx context.Context, id int64) (*dto.UserAuth, error) {
				return &dto.UserAuth{ID: id, Username: "user1", AvatarURL: "https://cdn.example/avatar.png"}, nil
			},
		},
	}

	// ------------------------------------------------------- //

	req := &dto.GetUserRequest{
		ID: 1,
	}

	findCalled := false
	UserRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, id int64) error {
		findCalled = true
		return nil
	}

	// ------------------------------------------------------- //

	res, err := u.Current(context.Background(), *req)

	// ------------------------------------------------------- //

	require.NoError(t, err)
	require.Equal(t, "https://cdn.example/avatar.png", res.AvatarURL)
	require.False(t, findCalled, "a cache hit must not hit the database")
}

func TestUserUsecaseImpl_Follow_Success(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	userRepository := &mock.UserRepositoryMock{}
	followRepository := &mock.FollowRepositoryMock{}
	userProducer := &mock.UserProducerMock{}

	u := &userusecase.UserUsecaseImpl{
		DB:               gormDB,
		UserRepository:   userRepository,
		FollowRepository: followRepository,
		UserProducer:     userProducer,
	}

	userRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		require.Equal(t, int64(9), id)
		user.ID = id
		return nil
	}

	followRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, follow *entity.Follow) error {
		require.Equal(t, int64(1), follow.FollowerID)
		require.Equal(t, int64(9), follow.FollowingID)
		follow.ID = 77
		return nil
	}

	var sentEvent *dto.UserFollowedEvent
	userProducer.SendUserFollowedFunc = func(ctx context.Context, db *gorm.DB, event *dto.UserFollowedEvent) error {
		sentEvent = event
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1})

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectCommit()

	err := u.Follow(ctx, dto.FollowUserRequest{FollowingID: 9})

	require.Nil(t, err)
	require.NotNil(t, sentEvent)
	require.Equal(t, int64(1), sentEvent.FollowerID)
	require.Equal(t, int64(9), sentEvent.FollowingID)
	require.Equal(t, 1, sentEvent.Count)
}

func TestUserUsecaseImpl_Follow_Success_AlreadyFollowing(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	userRepository := &mock.UserRepositoryMock{}
	followRepository := &mock.FollowRepositoryMock{}
	// UserProducer is left without funcs on purpose: a duplicate follow must not
	// publish a stats event, so any call would panic and fail the test.
	userProducer := &mock.UserProducerMock{}

	u := &userusecase.UserUsecaseImpl{
		DB:               gormDB,
		UserRepository:   userRepository,
		FollowRepository: followRepository,
		UserProducer:     userProducer,
	}

	userRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		return nil
	}

	followRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, follow *entity.Follow) error {
		// Mirrors the repository, which wraps the sentinel with its call site.
		return errkit.AddFuncName(repository.ErrAlreadyExists, "userusecase_test.TestUserUsecaseImpl_Follow_Success_AlreadyFollowing")
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1})

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectCommit()

	err := u.Follow(ctx, dto.FollowUserRequest{FollowingID: 9})

	require.Nil(t, err)
}

func TestUserUsecaseImpl_Follow_Fail_SelfFollow(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	userRepository := &mock.UserRepositoryMock{}

	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		UserRepository: userRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 5})

	err := u.Follow(ctx, dto.FollowUserRequest{FollowingID: 5})

	require.NotNil(t, err)
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestUserUsecaseImpl_Follow_Fail_InvalidFollowingID(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	u := &userusecase.UserUsecaseImpl{DB: gormDB}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 5})

	for _, followingID := range []int64{0, -3} {
		err := u.Follow(ctx, dto.FollowUserRequest{FollowingID: followingID})

		require.NotNil(t, err)
		require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
	}
}

func TestUserUsecaseImpl_Follow_Fail_TargetNotFound(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	userRepository := &mock.UserRepositoryMock{}

	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		UserRepository: userRepository,
	}

	userRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		err := errors.New("user not found")
		return errkit.AddFuncName(errkit.SetCode(err, http.StatusNotFound), "userusecase_test.TestUserUsecaseImpl_Follow_Fail_TargetNotFound")
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1})

	err := u.Follow(ctx, dto.FollowUserRequest{FollowingID: 9})

	require.NotNil(t, err)
	require.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}

func TestUserUsecaseImpl_Follow_Fail_Create(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	userRepository := &mock.UserRepositoryMock{}
	followRepository := &mock.FollowRepositoryMock{}

	u := &userusecase.UserUsecaseImpl{
		DB:               gormDB,
		UserRepository:   userRepository,
		FollowRepository: followRepository,
		UserProducer:     &mock.UserProducerMock{},
	}

	userRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		return nil
	}

	followRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, follow *entity.Follow) error {
		return assert.AnError
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1})

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectRollback()

	err := u.Follow(ctx, dto.FollowUserRequest{FollowingID: 9})

	require.ErrorIs(t, err, assert.AnError)
}

func TestUserUsecaseImpl_Follow_Fail_Send(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	userRepository := &mock.UserRepositoryMock{}
	followRepository := &mock.FollowRepositoryMock{}
	userProducer := &mock.UserProducerMock{}

	u := &userusecase.UserUsecaseImpl{
		DB:               gormDB,
		UserRepository:   userRepository,
		FollowRepository: followRepository,
		UserProducer:     userProducer,
	}

	userRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		return nil
	}

	followRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, follow *entity.Follow) error {
		return nil
	}

	userProducer.SendUserFollowedFunc = func(ctx context.Context, db *gorm.DB, event *dto.UserFollowedEvent) error {
		return assert.AnError
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1})

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectRollback()

	err := u.Follow(ctx, dto.FollowUserRequest{FollowingID: 9})

	require.ErrorIs(t, err, assert.AnError)
}

func TestUserUsecaseImpl_GetFollowers_Success_FirstPage(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	followRepository := &mock.FollowRepositoryMock{}
	userRepository := &mock.UserRepositoryMock{}

	u := &userusecase.UserUsecaseImpl{
		DB:               gormDB,
		FollowRepository: followRepository,
		UserRepository:   userRepository,
	}

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	followRepository.FindFollowersByFollowingIDFunc = func(ctx context.Context, db *gorm.DB, followList *entity.FollowList, followingID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		require.Equal(t, int64(9), followingID)
		require.Equal(t, int64(0), cursorID)
		require.Equal(t, dto.DefaultPageLimit+1, limit)
		*followList = entity.FollowList{
			{ID: 30, FollowerID: 4, FollowingID: 9, CreatedAt: base.Add(2 * time.Hour)},
			{ID: 20, FollowerID: 5, FollowingID: 9, CreatedAt: base.Add(1 * time.Hour)},
		}
		return nil
	}
	userRepository.FindByIDsFunc = func(ctx context.Context, db *gorm.DB, userList *entity.UserList, ids []int64) error {
		require.ElementsMatch(t, []int64{4, 5}, ids)
		// intentionally out of order to prove the usecase reorders.
		*userList = entity.UserList{
			{ID: 5, Username: "bob"},
			{ID: 4, Username: "alice"},
		}
		return nil
	}

	res, err := u.GetFollowers(context.Background(), dto.FollowersRequest{UserID: 9})

	require.Nil(t, err)
	require.Len(t, res.Data, 2)
	require.Empty(t, res.NextCursor)
	require.Equal(t, int64(4), res.Data[0].ID)
	require.Equal(t, "alice", res.Data[0].Username)
	require.Equal(t, int64(5), res.Data[1].ID)
}

// A follower entry is another user's data: it must never carry their email.
func TestUserUsecaseImpl_GetFollowers_Success_NoEmailExposed(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	followRepository := &mock.FollowRepositoryMock{}
	userRepository := &mock.UserRepositoryMock{}

	u := &userusecase.UserUsecaseImpl{
		DB:               gormDB,
		FollowRepository: followRepository,
		UserRepository:   userRepository,
	}

	followRepository.FindFollowersByFollowingIDFunc = func(ctx context.Context, db *gorm.DB, followList *entity.FollowList, followingID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		*followList = entity.FollowList{{ID: 1, FollowerID: 4, FollowingID: 9}}
		return nil
	}
	userRepository.FindByIDsFunc = func(ctx context.Context, db *gorm.DB, userList *entity.UserList, ids []int64) error {
		*userList = entity.UserList{{ID: 4, Username: "alice", Name: "Alice", Email: "alice@example.com"}}
		return nil
	}

	res, err := u.GetFollowers(context.Background(), dto.FollowersRequest{UserID: 9})
	require.Nil(t, err)
	require.Len(t, res.Data, 1)

	payload, err := json.Marshal(res)
	require.Nil(t, err)
	require.NotContains(t, string(payload), "email")
	require.NotContains(t, string(payload), "alice@example.com")
}

func TestUserUsecaseImpl_GetFollowers_Success_NextPage(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	followRepository := &mock.FollowRepositoryMock{}
	userRepository := &mock.UserRepositoryMock{}

	u := &userusecase.UserUsecaseImpl{
		DB:               gormDB,
		FollowRepository: followRepository,
		UserRepository:   userRepository,
	}

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cursor := pagination.Encode(pagination.Cursor{CreatedAt: base, ID: 100})

	followRepository.FindFollowersByFollowingIDFunc = func(ctx context.Context, db *gorm.DB, followList *entity.FollowList, followingID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		require.Equal(t, int64(100), cursorID)
		require.True(t, base.Equal(cursorCreatedAt))
		require.Equal(t, 3, limit)
		*followList = entity.FollowList{
			{ID: 3, FollowerID: 3, CreatedAt: base.Add(-time.Hour)},
			{ID: 2, FollowerID: 2, CreatedAt: base.Add(-2 * time.Hour)},
			{ID: 1, FollowerID: 1, CreatedAt: base.Add(-3 * time.Hour)},
		}
		return nil
	}
	userRepository.FindByIDsFunc = func(ctx context.Context, db *gorm.DB, userList *entity.UserList, ids []int64) error {
		*userList = entity.UserList{{ID: 3}, {ID: 2}}
		return nil
	}

	req := dto.FollowersRequest{UserID: 9, Page: dto.PageRequest{Limit: 2, Cursor: cursor}}
	res, err := u.GetFollowers(context.Background(), req)

	require.Nil(t, err)
	require.Len(t, res.Data, 2)

	next, ok, err := pagination.Decode(res.NextCursor)
	require.Nil(t, err)
	require.True(t, ok)
	require.Equal(t, int64(2), next.ID)
}

func TestUserUsecaseImpl_GetFollowers_Fail_InvalidCursor(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	u := &userusecase.UserUsecaseImpl{DB: gormDB}

	req := dto.FollowersRequest{UserID: 9, Page: dto.PageRequest{Cursor: "not-a-valid-cursor"}}
	res, err := u.GetFollowers(context.Background(), req)

	require.Equal(t, dto.FollowersResponse{}, res)
	require.NotNil(t, err)
}

func TestUserUsecaseImpl_GetFollowers_Fail_FollowRepository(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	followRepository := &mock.FollowRepositoryMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:               gormDB,
		FollowRepository: followRepository,
		UserRepository:   &mock.UserRepositoryMock{},
	}

	followRepository.FindFollowersByFollowingIDFunc = func(ctx context.Context, db *gorm.DB, followList *entity.FollowList, followingID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		return assert.AnError
	}

	res, err := u.GetFollowers(context.Background(), dto.FollowersRequest{UserID: 9})

	require.Equal(t, dto.FollowersResponse{}, res)
	require.ErrorIs(t, err, assert.AnError)
}

func TestUserUsecaseImpl_GetFollowings_Success_FirstPage(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	followRepository := &mock.FollowRepositoryMock{}
	userRepository := &mock.UserRepositoryMock{}

	u := &userusecase.UserUsecaseImpl{
		DB:               gormDB,
		FollowRepository: followRepository,
		UserRepository:   userRepository,
	}

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	followRepository.FindFollowingsByFollowerIDFunc = func(ctx context.Context, db *gorm.DB, followList *entity.FollowList, followerID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		require.Equal(t, int64(9), followerID)
		require.Equal(t, int64(0), cursorID)
		require.Equal(t, dto.DefaultPageLimit+1, limit)
		*followList = entity.FollowList{
			{ID: 30, FollowerID: 9, FollowingID: 4, CreatedAt: base.Add(2 * time.Hour)},
			{ID: 20, FollowerID: 9, FollowingID: 5, CreatedAt: base.Add(1 * time.Hour)},
		}
		return nil
	}
	userRepository.FindByIDsFunc = func(ctx context.Context, db *gorm.DB, userList *entity.UserList, ids []int64) error {
		require.ElementsMatch(t, []int64{4, 5}, ids)
		// intentionally out of order to prove the usecase reorders.
		*userList = entity.UserList{
			{ID: 5, Username: "bob"},
			{ID: 4, Username: "alice"},
		}
		return nil
	}

	res, err := u.GetFollowings(context.Background(), dto.FollowingsRequest{UserID: 9})

	require.Nil(t, err)
	require.Len(t, res.Data, 2)
	require.Empty(t, res.NextCursor)
	require.Equal(t, int64(4), res.Data[0].ID)
	require.Equal(t, "alice", res.Data[0].Username)
	require.Equal(t, int64(5), res.Data[1].ID)
}

// A following entry is another user's data: it must never carry their email.
func TestUserUsecaseImpl_GetFollowings_Success_NoEmailExposed(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	followRepository := &mock.FollowRepositoryMock{}
	userRepository := &mock.UserRepositoryMock{}

	u := &userusecase.UserUsecaseImpl{
		DB:               gormDB,
		FollowRepository: followRepository,
		UserRepository:   userRepository,
	}

	followRepository.FindFollowingsByFollowerIDFunc = func(ctx context.Context, db *gorm.DB, followList *entity.FollowList, followerID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		*followList = entity.FollowList{{ID: 1, FollowerID: 9, FollowingID: 4}}
		return nil
	}
	userRepository.FindByIDsFunc = func(ctx context.Context, db *gorm.DB, userList *entity.UserList, ids []int64) error {
		*userList = entity.UserList{{ID: 4, Username: "alice", Name: "Alice", Email: "alice@example.com"}}
		return nil
	}

	res, err := u.GetFollowings(context.Background(), dto.FollowingsRequest{UserID: 9})
	require.Nil(t, err)
	require.Len(t, res.Data, 1)

	payload, err := json.Marshal(res)
	require.Nil(t, err)
	require.NotContains(t, string(payload), "email")
	require.NotContains(t, string(payload), "alice@example.com")
}

func TestUserUsecaseImpl_GetFollowings_Success_NextPage(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	followRepository := &mock.FollowRepositoryMock{}
	userRepository := &mock.UserRepositoryMock{}

	u := &userusecase.UserUsecaseImpl{
		DB:               gormDB,
		FollowRepository: followRepository,
		UserRepository:   userRepository,
	}

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cursor := pagination.Encode(pagination.Cursor{CreatedAt: base, ID: 100})

	followRepository.FindFollowingsByFollowerIDFunc = func(ctx context.Context, db *gorm.DB, followList *entity.FollowList, followerID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		require.Equal(t, int64(100), cursorID)
		require.True(t, base.Equal(cursorCreatedAt))
		require.Equal(t, 3, limit)
		*followList = entity.FollowList{
			{ID: 3, FollowingID: 3, CreatedAt: base.Add(-time.Hour)},
			{ID: 2, FollowingID: 2, CreatedAt: base.Add(-2 * time.Hour)},
			{ID: 1, FollowingID: 1, CreatedAt: base.Add(-3 * time.Hour)},
		}
		return nil
	}
	userRepository.FindByIDsFunc = func(ctx context.Context, db *gorm.DB, userList *entity.UserList, ids []int64) error {
		*userList = entity.UserList{{ID: 3}, {ID: 2}}
		return nil
	}

	req := dto.FollowingsRequest{UserID: 9, Page: dto.PageRequest{Limit: 2, Cursor: cursor}}
	res, err := u.GetFollowings(context.Background(), req)

	require.Nil(t, err)
	require.Len(t, res.Data, 2)

	next, ok, err := pagination.Decode(res.NextCursor)
	require.Nil(t, err)
	require.True(t, ok)
	require.Equal(t, int64(2), next.ID)
}

func TestUserUsecaseImpl_GetFollowings_Fail_InvalidCursor(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	u := &userusecase.UserUsecaseImpl{DB: gormDB}

	req := dto.FollowingsRequest{UserID: 9, Page: dto.PageRequest{Cursor: "not-a-valid-cursor"}}
	res, err := u.GetFollowings(context.Background(), req)

	require.Equal(t, dto.FollowingsResponse{}, res)
	require.NotNil(t, err)
}

func TestUserUsecaseImpl_GetFollowings_Fail_FollowRepository(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	followRepository := &mock.FollowRepositoryMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:               gormDB,
		FollowRepository: followRepository,
		UserRepository:   &mock.UserRepositoryMock{},
	}

	followRepository.FindFollowingsByFollowerIDFunc = func(ctx context.Context, db *gorm.DB, followList *entity.FollowList, followerID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		return assert.AnError
	}

	res, err := u.GetFollowings(context.Background(), dto.FollowingsRequest{UserID: 9})

	require.Equal(t, dto.FollowingsResponse{}, res)
	require.ErrorIs(t, err, assert.AnError)
}

func TestUserUsecaseImpl_GetProfile_Success(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	userRepository := &mock.UserRepositoryMock{}
	userStatRepository := &mock.UserStatRepositoryMock{}

	u := &userusecase.UserUsecaseImpl{
		DB:                 gormDB,
		UserRepository:     userRepository,
		UserStatRepository: userStatRepository,
	}

	userRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		require.Equal(t, int64(3), id)
		*user = entity.User{ID: 3, Username: "alice", Name: "Alice", AvatarURL: "https://cdn.example/alice.png", Bio: "hello bio"}
		return nil
	}
	userStatRepository.FindByUserIDFunc = func(ctx context.Context, db *gorm.DB, userStat *entity.UserStat, userID int64) error {
		*userStat = entity.UserStat{FollowerCount: 10, FollowingCount: 4}
		return nil
	}

	res, err := u.GetProfile(context.Background(), dto.GetProfileRequest{ID: 3})

	require.Nil(t, err)
	require.Equal(t, int64(3), res.ID)
	require.Equal(t, "alice", res.Username)
	require.Equal(t, "https://cdn.example/alice.png", res.AvatarURL)
	require.Equal(t, "hello bio", res.Bio)
	require.Equal(t, 10, res.FollowerCount)
	require.Equal(t, 4, res.FollowingCount)
}

func TestUserUsecaseImpl_GetProfile_Success_NoStatRow(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	userRepository := &mock.UserRepositoryMock{}
	userStatRepository := &mock.UserStatRepositoryMock{}

	u := &userusecase.UserUsecaseImpl{
		DB:                 gormDB,
		UserRepository:     userRepository,
		UserStatRepository: userStatRepository,
	}

	userRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		*user = entity.User{ID: 3, Username: "alice"}
		return nil
	}
	// userStat is left zero-valued: a user with no user_stats row.
	userStatRepository.FindByUserIDFunc = func(ctx context.Context, db *gorm.DB, userStat *entity.UserStat, userID int64) error {
		return nil
	}

	res, err := u.GetProfile(context.Background(), dto.GetProfileRequest{ID: 3})

	require.Nil(t, err)
	require.Equal(t, 0, res.FollowerCount)
	require.Equal(t, 0, res.FollowingCount)
}

func TestUserUsecaseImpl_GetProfile_Fail_ValidateStruct(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	u := &userusecase.UserUsecaseImpl{
		DB:                 gormDB,
		UserRepository:     &mock.UserRepositoryMock{},
		UserStatRepository: &mock.UserStatRepositoryMock{},
	}

	res, err := u.GetProfile(context.Background(), dto.GetProfileRequest{ID: 0})

	require.Equal(t, dto.ProfileResponse{}, res)
	require.NotNil(t, err)
	var verrs validator.ValidationErrors
	require.ErrorAs(t, err, &verrs)
}

func TestUserUsecaseImpl_GetProfile_Fail_FindByID(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	userRepository := &mock.UserRepositoryMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:                 gormDB,
		UserRepository:     userRepository,
		UserStatRepository: &mock.UserStatRepositoryMock{},
	}

	userRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		return assert.AnError
	}

	res, err := u.GetProfile(context.Background(), dto.GetProfileRequest{ID: 1})

	require.Equal(t, dto.ProfileResponse{}, res)
	require.ErrorIs(t, err, assert.AnError)
}

func newLoginUsecase(t *testing.T) (*userusecase.UserUsecaseImpl, *mock.UserRepositoryMock, *mock.UserProducerMock) {
	t.Helper()

	gormDB, _ := newFakeDB(t)
	repo := &mock.UserRepositoryMock{}
	producer := &mock.UserProducerMock{}

	cfg := config.NewConfig()
	cfg.SetAuthJWTSecret("test-secret")
	cfg.SetAuthJWTIssuer("test-issuer")
	cfg.SetAuthJWTExpireSeconds(60)

	u := &userusecase.UserUsecaseImpl{
		Config:         cfg,
		DB:             gormDB,
		UserRepository: repo,
		UserProducer:   producer,
		UserCache:      newUserCacheMock(t),
	}

	return u, repo, producer
}

func TestUserUsecaseImpl_Login_Success(t *testing.T) {
	u, repo, producer := newLoginUsecase(t)

	req := &dto.LoginUserRequest{
		Username: "user1",
		Password: "password1",
	}

	repo.FindByUsernameFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, username string) error {
		pw, err := bcrypt.GenerateFromPassword([]byte("password1"), bcrypt.DefaultCost)
		require.NoError(t, err)
		entityMoqParam.Password = string(pw)
		entityMoqParam.ID = 123
		entityMoqParam.Username = username
		entityMoqParam.AvatarURL = "https://cdn.example/avatar.png"
		return nil
	}

	producer.SendUserFollowedFunc = func(ctx context.Context, db *gorm.DB, event *dto.UserFollowedEvent) error {
		return nil
	}

	res, err := u.Login(context.Background(), *req)
	require.NoError(t, err)
	require.NotNil(t, res)
	require.NotEmpty(t, res.Token)
	require.Equal(t, "https://cdn.example/avatar.png", res.AvatarURL)

	claims := &jwt.RegisteredClaims{}
	token, err := jwt.ParseWithClaims(res.Token, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(u.Config.GetAuthJWTSecret()), nil
	})
	require.NoError(t, err)
	require.True(t, token.Valid)
	require.Equal(t, "123", claims.Subject)
	require.Equal(t, u.Config.GetAuthJWTIssuer(), claims.Issuer)
	require.NotNil(t, claims.ExpiresAt)
	assert.WithinDuration(t, time.Now().Add(time.Minute), claims.ExpiresAt.Time, time.Minute)
}

func TestUserUsecaseImpl_Login_Fail_ValidateStruct(t *testing.T) {
	u, repo, producer := newLoginUsecase(t)

	req := &dto.LoginUserRequest{
		Username: "",
		Password: "password1",
	}

	repo.FindByUsernameFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, username string) error {
		pw, err := bcrypt.GenerateFromPassword([]byte("password1"), bcrypt.DefaultCost)
		require.NoError(t, err)
		entityMoqParam.Password = string(pw)
		entityMoqParam.ID = 123
		entityMoqParam.Username = username
		return nil
	}

	producer.SendUserFollowedFunc = func(ctx context.Context, db *gorm.DB, event *dto.UserFollowedEvent) error {
		return nil
	}

	res, err := u.Login(context.Background(), *req)

	require.Equal(t, dto.UserLoginResponse{}, res)
	require.NotNil(t, err)
	var verrs validator.ValidationErrors
	require.ErrorAs(t, err, &verrs)
}

func TestUserUsecaseImpl_Login_Fail_FindByUsername(t *testing.T) {
	u, repo, producer := newLoginUsecase(t)

	req := &dto.LoginUserRequest{
		Username: "user1",
		Password: "password1",
	}

	repo.FindByUsernameFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, username string) error {
		return assert.AnError
	}

	producer.SendUserFollowedFunc = func(ctx context.Context, db *gorm.DB, event *dto.UserFollowedEvent) error {
		return nil
	}

	res, err := u.Login(context.Background(), *req)

	require.Equal(t, dto.UserLoginResponse{}, res)
	require.NotNil(t, err)
	assert.Equal(t, http.StatusUnauthorized, errkit.GetHTTPError(err).HTTPCode)
}

func TestUserUsecaseImpl_Login_Fail_CompareHashAndPassword(t *testing.T) {
	u, repo, producer := newLoginUsecase(t)

	req := &dto.LoginUserRequest{
		Username: "user1",
		Password: "password1",
	}

	repo.FindByUsernameFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, username string) error {
		pw, err := bcrypt.GenerateFromPassword([]byte("password2"), bcrypt.DefaultCost)
		require.NoError(t, err)
		entityMoqParam.Password = string(pw)
		entityMoqParam.ID = 123
		entityMoqParam.Username = username
		return nil
	}

	producer.SendUserFollowedFunc = func(ctx context.Context, db *gorm.DB, event *dto.UserFollowedEvent) error {
		return nil
	}

	res, err := u.Login(context.Background(), *req)

	require.Equal(t, dto.UserLoginResponse{}, res)
	require.NotNil(t, err)
}

func TestUserUsecaseImpl_Login_Fail_SignAccessToken(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	repo := &mock.UserRepositoryMock{}
	producer := &mock.UserProducerMock{}

	cfg := config.NewConfig()
	cfg.SetAuthJWTSecret("")
	cfg.SetAuthJWTIssuer("test-issuer")
	cfg.SetAuthJWTExpireSeconds(60)

	u := &userusecase.UserUsecaseImpl{
		Config:         cfg,
		DB:             gormDB,
		UserRepository: repo,
		UserProducer:   producer,
		UserCache:      newUserCacheMock(t),
	}

	req := &dto.LoginUserRequest{
		Username: "user1",
		Password: "password1",
	}

	repo.FindByUsernameFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, username string) error {
		pw, err := bcrypt.GenerateFromPassword([]byte("password1"), bcrypt.DefaultCost)
		require.NoError(t, err)
		entityMoqParam.Password = string(pw)
		entityMoqParam.ID = 123
		entityMoqParam.Username = username
		return nil
	}

	producer.SendUserFollowedFunc = func(ctx context.Context, db *gorm.DB, event *dto.UserFollowedEvent) error {
		return nil
	}

	res, err := u.Login(context.Background(), *req)

	require.Equal(t, dto.UserLoginResponse{}, res)
	require.NotNil(t, err)
}

func TestUserUsecaseImpl_Login_UnknownUserStillRunsBcrypt(t *testing.T) {
	u, repo, _ := newLoginUsecase(t)

	repo.FindByUsernameFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, username string) error {
		return gorm.ErrRecordNotFound
	}

	start := time.Now()
	_, err := u.Login(context.Background(), dto.LoginUserRequest{Username: "ghost", Password: "password1234"})
	elapsed := time.Since(start)

	require.Error(t, err)
	assert.Equal(t, http.StatusUnauthorized, errkit.GetHTTPError(err).HTTPCode)
	assert.GreaterOrEqual(t, elapsed, 10*time.Millisecond)
}

func TestUserUsecaseImpl_Create_RejectsShortPassword(t *testing.T) {
	u, _, _ := newLoginUsecase(t)

	_, err := u.Create(context.Background(), dto.RegisterUserRequest{
		Username: "user1",
		Password: "short",
		Name:     "User One",
		Email:    "user1@example.com",
	})

	require.Error(t, err)
	assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestUserUsecaseImpl_Login_RejectsUnverifiedEmailWhenEnforced(t *testing.T) {
	u, repo, _ := newLoginUsecase(t)
	u.Config.SetAuthEnforceEmailVerification(true)

	repo.FindByUsernameFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, username string) error {
		pw, err := bcrypt.GenerateFromPassword([]byte("password1234"), bcrypt.DefaultCost)
		require.NoError(t, err)
		user.ID = 123
		user.Username = username
		user.Password = string(pw)
		return nil
	}

	res, err := u.Login(context.Background(), dto.LoginUserRequest{Username: "user1", Password: "password1234"})

	require.Equal(t, dto.UserLoginResponse{}, res)
	require.Error(t, err)
	assert.Equal(t, http.StatusForbidden, errkit.GetHTTPError(err).HTTPCode)
}

func TestUserUsecaseImpl_Login_AllowsUnverifiedEmailWhenNotEnforced(t *testing.T) {
	u, repo, _ := newLoginUsecase(t)
	u.Config.SetAuthEnforceEmailVerification(false)

	repo.FindByUsernameFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, username string) error {
		pw, err := bcrypt.GenerateFromPassword([]byte("password1234"), bcrypt.DefaultCost)
		require.NoError(t, err)
		user.ID = 123
		user.Username = username
		user.Password = string(pw)
		return nil
	}

	res, err := u.Login(context.Background(), dto.LoginUserRequest{Username: "user1", Password: "password1234"})

	require.NoError(t, err)
	assert.NotEmpty(t, res.Token)
}

func TestUserUsecaseImpl_NotifyUserBeingFollowed_EmitsNotif(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	notifUsecase := &mock.NotifUsecaseMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:           gormDB,
		NotifUsecase: notifUsecase,
	}
	var got dto.NotifyRequest
	notifUsecase.NotifyFunc = func(ctx context.Context, req dto.NotifyRequest) error {
		got = req
		return nil
	}
	err := u.NotifyUserBeingFollowed(context.Background(), dto.NotifyUserBeingFollowedRequest{
		FollowerID:  4,
		FollowingID: 9,
	})
	require.Nil(t, err)
	require.Equal(t, int64(9), got.UserID)
	require.Equal(t, int64(4), got.ActorID)
	require.Equal(t, entity.NotificationTypeFollow, got.Type)
}

func TestUserUsecaseImpl_SendEmailVerification_Success(t *testing.T) {
	emailSender := &mock.SenderMock{}
	u := &userusecase.UserUsecaseImpl{
		EmailSender: emailSender,
	}

	// ------------------------------------------------------- //

	var sent dto.SendVerificationEmailRequest
	emailSender.SendVerificationEmailFunc = func(ctx context.Context, req dto.SendVerificationEmailRequest) error {
		sent = req
		return nil
	}

	// ------------------------------------------------------- //

	err := u.SendEmailVerification(context.Background(), dto.EmailVerificationEvent{
		UserID: 7,
		Email:  "user1@example.com",
		Name:   "name1",
		Token:  "token-123",
	})

	// ------------------------------------------------------- //

	require.Nil(t, err)
	require.Equal(t, "user1@example.com", sent.To)
	require.Equal(t, "name1", sent.Name)
	require.Equal(t, "token-123", sent.Token)
}

func TestUserUsecaseImpl_SendEmailVerification_Fail_ValidateStruct(t *testing.T) {
	u := &userusecase.UserUsecaseImpl{
		EmailSender: &mock.SenderMock{},
	}

	err := u.SendEmailVerification(context.Background(), dto.EmailVerificationEvent{})

	require.NotNil(t, err)
}

func TestUserUsecaseImpl_SendEmailVerification_Fail_Sender(t *testing.T) {
	emailSender := &mock.SenderMock{}
	u := &userusecase.UserUsecaseImpl{
		EmailSender: emailSender,
	}

	emailSender.SendVerificationEmailFunc = func(ctx context.Context, req dto.SendVerificationEmailRequest) error {
		return assert.AnError
	}

	err := u.SendEmailVerification(context.Background(), dto.EmailVerificationEvent{
		UserID: 7,
		Email:  "user1@example.com",
		Token:  "token-123",
	})

	require.NotNil(t, err)
}

func TestUserUsecaseImpl_Unfollow_Success(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	followRepository := &mock.FollowRepositoryMock{}
	userProducer := &mock.UserProducerMock{}

	u := &userusecase.UserUsecaseImpl{
		DB:               gormDB,
		FollowRepository: followRepository,
		UserProducer:     userProducer,
	}

	followRepository.DeleteByFollowerIDAndFollowingIDFunc = func(ctx context.Context, db *gorm.DB, followerID int64, followingID int64) (int64, error) {
		require.Equal(t, int64(1), followerID)
		require.Equal(t, int64(9), followingID)
		return 1, nil
	}

	var sentEvent *dto.UserFollowedEvent
	userProducer.SendUserFollowedFunc = func(ctx context.Context, db *gorm.DB, event *dto.UserFollowedEvent) error {
		sentEvent = event
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1})

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectCommit()

	err := u.Unfollow(ctx, dto.UnfollowUserRequest{FollowingID: 9})

	require.Nil(t, err)
	require.NotNil(t, sentEvent)
	require.Equal(t, int64(9), sentEvent.FollowingID)
	require.Equal(t, -1, sentEvent.Count)
}

func TestUserUsecaseImpl_Unfollow_Success_MultipleRowsRemoved(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	followRepository := &mock.FollowRepositoryMock{}
	userProducer := &mock.UserProducerMock{}

	u := &userusecase.UserUsecaseImpl{
		DB:               gormDB,
		FollowRepository: followRepository,
		UserProducer:     userProducer,
	}

	// Rows accumulated before the active-edge unique index existed.
	followRepository.DeleteByFollowerIDAndFollowingIDFunc = func(ctx context.Context, db *gorm.DB, followerID int64, followingID int64) (int64, error) {
		return 4, nil
	}

	var sentEvent *dto.UserFollowedEvent
	userProducer.SendUserFollowedFunc = func(ctx context.Context, db *gorm.DB, event *dto.UserFollowedEvent) error {
		sentEvent = event
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1})

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectCommit()

	err := u.Unfollow(ctx, dto.UnfollowUserRequest{FollowingID: 9})

	require.Nil(t, err)
	require.NotNil(t, sentEvent)
	require.Equal(t, -4, sentEvent.Count)
}

func TestUserUsecaseImpl_Unfollow_Fail_ValidateStruct(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	u := &userusecase.UserUsecaseImpl{DB: gormDB}

	err := u.Unfollow(context.Background(), dto.UnfollowUserRequest{FollowingID: 0})

	require.NotNil(t, err)
}

func TestUserUsecaseImpl_Unfollow_Fail_NotFollowing(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	followRepository := &mock.FollowRepositoryMock{}

	u := &userusecase.UserUsecaseImpl{
		DB:               gormDB,
		FollowRepository: followRepository,
		UserProducer:     &mock.UserProducerMock{},
	}

	followRepository.DeleteByFollowerIDAndFollowingIDFunc = func(ctx context.Context, db *gorm.DB, followerID int64, followingID int64) (int64, error) {
		return 0, nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1})

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectRollback()

	err := u.Unfollow(ctx, dto.UnfollowUserRequest{FollowingID: 9})

	require.NotNil(t, err)
	require.Equal(t, 404, errkit.GetHTTPError(err).HTTPCode)
}

func TestUserUsecaseImpl_Unfollow_Fail_DeleteRepository(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	followRepository := &mock.FollowRepositoryMock{}

	u := &userusecase.UserUsecaseImpl{
		DB:               gormDB,
		FollowRepository: followRepository,
		UserProducer:     &mock.UserProducerMock{},
	}

	followRepository.DeleteByFollowerIDAndFollowingIDFunc = func(ctx context.Context, db *gorm.DB, followerID int64, followingID int64) (int64, error) {
		return 0, assert.AnError
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1})

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectRollback()

	err := u.Unfollow(ctx, dto.UnfollowUserRequest{FollowingID: 9})

	require.ErrorIs(t, err, assert.AnError)
}

func TestUserUsecaseImpl_Update_Success(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	UserRepository := &mock.UserRepositoryMock{}
	UserProducer := &mock.UserProducerMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		Config:         config.NewConfig(),
		UserRepository: UserRepository,
		UserProducer:   UserProducer,
		UserCache:      newUserCacheMock(t),
	}

	// ------------------------------------------------------- //

	req := &dto.UpdateUserRequest{
		ID:              1,
		Password:        "password1234",
		CurrentPassword: "current-password",
		Name:            "name1",
	}

	UserRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, id int64) error {
		pw, err := bcrypt.GenerateFromPassword([]byte("current-password"), bcrypt.DefaultCost)
		require.NoError(t, err)
		entityMoqParam.Password = string(pw)
		return nil
	}

	UserRepository.UpdateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User) error {
		return nil
	}

	UserProducer.SendUserFollowedFunc = func(ctx context.Context, db *gorm.DB, event *dto.UserFollowedEvent) error {
		return nil
	}

	// ------------------------------------------------------- //

	res, err := u.Update(context.Background(), *req)

	// ------------------------------------------------------- //

	expected := dto.UserResponse{Name: "name1"}

	require.Equal(t, expected, res)
	require.Nil(t, err)
}

func TestUserUsecaseImpl_Update_Fail_ValidateStruct(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	UserRepository := &mock.UserRepositoryMock{}
	UserProducer := &mock.UserProducerMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		Config:         config.NewConfig(),
		UserRepository: UserRepository,
		UserProducer:   UserProducer,
		UserCache:      newUserCacheMock(t),
	}

	// ------------------------------------------------------- //

	req := &dto.UpdateUserRequest{
		ID: 0,
	}

	UserRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, id int64) error {
		return nil
	}

	UserRepository.UpdateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User) error {
		return nil
	}

	UserProducer.SendUserFollowedFunc = func(ctx context.Context, db *gorm.DB, event *dto.UserFollowedEvent) error {
		return nil
	}

	// ------------------------------------------------------- //

	res, err := u.Update(context.Background(), *req)

	// ------------------------------------------------------- //

	var expected dto.UserResponse

	require.Equal(t, expected, res)
	require.NotNil(t, err)
	var verrs validator.ValidationErrors
	require.ErrorAs(t, err, &verrs)
}

func TestUserUsecaseImpl_Update_Fail_FindByID(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	UserRepository := &mock.UserRepositoryMock{}
	UserProducer := &mock.UserProducerMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		Config:         config.NewConfig(),
		UserRepository: UserRepository,
		UserProducer:   UserProducer,
		UserCache:      newUserCacheMock(t),
	}

	// ------------------------------------------------------- //

	req := &dto.UpdateUserRequest{
		ID: 1,
	}

	UserRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, id int64) error {
		return assert.AnError
	}

	UserRepository.UpdateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User) error {
		return nil
	}

	UserProducer.SendUserFollowedFunc = func(ctx context.Context, db *gorm.DB, event *dto.UserFollowedEvent) error {
		return nil
	}

	// ------------------------------------------------------- //

	res, err := u.Update(context.Background(), *req)

	// ------------------------------------------------------- //

	var expected dto.UserResponse

	require.Equal(t, expected, res)
	require.NotNil(t, err)
	require.ErrorIs(t, err, assert.AnError)
}

func TestUserUsecaseImpl_Update_Fail_Update(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	UserRepository := &mock.UserRepositoryMock{}
	UserProducer := &mock.UserProducerMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		Config:         config.NewConfig(),
		UserRepository: UserRepository,
		UserProducer:   UserProducer,
		UserCache:      newUserCacheMock(t),
	}

	// ------------------------------------------------------- //

	req := &dto.UpdateUserRequest{
		ID: 1,
	}

	UserRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, id int64) error {
		return nil
	}

	UserRepository.UpdateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User) error {
		return assert.AnError
	}

	UserProducer.SendUserFollowedFunc = func(ctx context.Context, db *gorm.DB, event *dto.UserFollowedEvent) error {
		return nil
	}

	// ------------------------------------------------------- //

	res, err := u.Update(context.Background(), *req)

	// ------------------------------------------------------- //

	var expected dto.UserResponse

	require.Equal(t, expected, res)
	require.NotNil(t, err)
	require.ErrorIs(t, err, assert.AnError)
}

func TestUserUsecaseImpl_Update_BumpsTokenVersionOnPasswordChange(t *testing.T) {
	u, repo := newUpdateUsecase(t)

	currentHash, err := bcrypt.GenerateFromPassword([]byte("current-password"), bcrypt.DefaultCost)
	require.NoError(t, err)

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		user.ID = id
		user.Password = string(currentHash)
		user.TokenVersion = 7
		return nil
	}

	var saved entity.User
	repo.UpdateFunc = func(ctx context.Context, db *gorm.DB, user *entity.User) error {
		saved = *user
		return nil
	}

	_, err = u.Update(context.Background(), dto.UpdateUserRequest{ID: 1, Password: "brand-new-password", CurrentPassword: "current-password"})
	require.NoError(t, err)
	assert.Equal(t, int64(8), saved.TokenVersion)
}

func TestUserUsecaseImpl_Update_Fail_MissingCurrentPassword(t *testing.T) {
	u, repo := newUpdateUsecase(t)

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		user.ID = id
		user.TokenVersion = 7
		return nil
	}

	updateCalled := false
	repo.UpdateFunc = func(ctx context.Context, db *gorm.DB, user *entity.User) error {
		updateCalled = true
		return nil
	}

	_, err := u.Update(context.Background(), dto.UpdateUserRequest{ID: 1, Password: "brand-new-password"})
	require.Error(t, err)
	assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
	assert.False(t, updateCalled, "a rejected password change must not touch the row")
}

func TestUserUsecaseImpl_Update_Fail_WrongCurrentPassword(t *testing.T) {
	u, repo := newUpdateUsecase(t)

	currentHash, err := bcrypt.GenerateFromPassword([]byte("current-password"), bcrypt.DefaultCost)
	require.NoError(t, err)

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		user.ID = id
		user.Password = string(currentHash)
		user.TokenVersion = 7
		return nil
	}

	updateCalled := false
	repo.UpdateFunc = func(ctx context.Context, db *gorm.DB, user *entity.User) error {
		updateCalled = true
		return nil
	}

	_, err = u.Update(context.Background(), dto.UpdateUserRequest{ID: 1, Password: "brand-new-password", CurrentPassword: "not-the-current-password"})
	require.Error(t, err)
	assert.Equal(t, http.StatusUnauthorized, errkit.GetHTTPError(err).HTTPCode)
	assert.False(t, updateCalled, "a rejected password change must not touch the row")
}

func TestUserUsecaseImpl_Update_SetsAvatarURL(t *testing.T) {
	u, repo := newUpdateUsecase(t)

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		user.ID = id
		user.Name = "name1"
		return nil
	}

	var saved entity.User
	repo.UpdateFunc = func(ctx context.Context, db *gorm.DB, user *entity.User) error {
		saved = *user
		return nil
	}

	avatar := "https://cdn.example/avatar.png"
	res, err := u.Update(context.Background(), dto.UpdateUserRequest{ID: 1, AvatarURL: &avatar})

	require.NoError(t, err)
	assert.Equal(t, avatar, saved.AvatarURL)
	assert.Equal(t, avatar, res.AvatarURL)
	assert.Equal(t, "name1", saved.Name)
}

func TestUserUsecaseImpl_Update_ClearsAvatarURLWithEmptyString(t *testing.T) {
	u, repo := newUpdateUsecase(t)

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		user.ID = id
		user.AvatarURL = "https://cdn.example/old.png"
		return nil
	}

	var saved entity.User
	repo.UpdateFunc = func(ctx context.Context, db *gorm.DB, user *entity.User) error {
		saved = *user
		return nil
	}

	empty := ""
	res, err := u.Update(context.Background(), dto.UpdateUserRequest{ID: 1, AvatarURL: &empty})

	require.NoError(t, err)
	assert.Empty(t, saved.AvatarURL)
	assert.Empty(t, res.AvatarURL)
}

func TestUserUsecaseImpl_Update_OmittedAvatarURLIsUnchanged(t *testing.T) {
	u, repo := newUpdateUsecase(t)

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		user.ID = id
		user.AvatarURL = "https://cdn.example/keep.png"
		return nil
	}

	var saved entity.User
	repo.UpdateFunc = func(ctx context.Context, db *gorm.DB, user *entity.User) error {
		saved = *user
		return nil
	}

	_, err := u.Update(context.Background(), dto.UpdateUserRequest{ID: 1, Name: "new name"})

	require.NoError(t, err)
	assert.Equal(t, "https://cdn.example/keep.png", saved.AvatarURL)
	assert.Equal(t, "new name", saved.Name)
}

func TestUserUsecaseImpl_Update_Fail_InvalidAvatarURL(t *testing.T) {
	u, repo := newUpdateUsecase(t)

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		user.ID = id
		return nil
	}

	updateCalled := false
	repo.UpdateFunc = func(ctx context.Context, db *gorm.DB, user *entity.User) error {
		updateCalled = true
		return nil
	}

	avatar := "javascript:alert(1)"
	_, err := u.Update(context.Background(), dto.UpdateUserRequest{ID: 1, AvatarURL: &avatar})

	require.Error(t, err)
	assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
	assert.False(t, updateCalled, "an invalid avatar URL must not touch the row")
}

func TestUserUsecaseImpl_Update_SetsBio(t *testing.T) {
	u, repo := newUpdateUsecase(t)

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		user.ID = id
		return nil
	}

	var saved entity.User
	repo.UpdateFunc = func(ctx context.Context, db *gorm.DB, user *entity.User) error {
		saved = *user
		return nil
	}

	bio := "building things on the internet"
	res, err := u.Update(context.Background(), dto.UpdateUserRequest{ID: 1, Bio: &bio})

	require.NoError(t, err)
	assert.Equal(t, bio, saved.Bio)
	assert.Equal(t, bio, res.Bio)
}

func TestUserUsecaseImpl_Update_ClearsBioWithEmptyString(t *testing.T) {
	u, repo := newUpdateUsecase(t)

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		user.ID = id
		user.Bio = "old bio"
		return nil
	}

	var saved entity.User
	repo.UpdateFunc = func(ctx context.Context, db *gorm.DB, user *entity.User) error {
		saved = *user
		return nil
	}

	empty := ""
	res, err := u.Update(context.Background(), dto.UpdateUserRequest{ID: 1, Bio: &empty})

	require.NoError(t, err)
	assert.Empty(t, saved.Bio)
	assert.Empty(t, res.Bio)
}

func TestUserUsecaseImpl_Update_OmittedBioIsUnchanged(t *testing.T) {
	u, repo := newUpdateUsecase(t)

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		user.ID = id
		user.Bio = "keep this bio"
		return nil
	}

	var saved entity.User
	repo.UpdateFunc = func(ctx context.Context, db *gorm.DB, user *entity.User) error {
		saved = *user
		return nil
	}

	_, err := u.Update(context.Background(), dto.UpdateUserRequest{ID: 1, Name: "new name"})

	require.NoError(t, err)
	assert.Equal(t, "keep this bio", saved.Bio)
}

func TestUserUsecaseImpl_Update_Fail_BioTooLong(t *testing.T) {
	u, repo := newUpdateUsecase(t)

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		user.ID = id
		return nil
	}

	updateCalled := false
	repo.UpdateFunc = func(ctx context.Context, db *gorm.DB, user *entity.User) error {
		updateCalled = true
		return nil
	}

	bio := strings.Repeat("a", 151)
	_, err := u.Update(context.Background(), dto.UpdateUserRequest{ID: 1, Bio: &bio})

	require.Error(t, err)
	assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
	assert.False(t, updateCalled, "an over-long bio must not touch the row")
}

func TestNewUserUsecase(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	DB := gormDB
	Config := config.NewConfig()

	var UserRepository repository.UserRepository = &mock.UserRepositoryMock{}
	var UserStatRepository repository.UserStatRepository = &mock.UserStatRepositoryMock{}
	var FollowRepository repository.FollowRepository = &mock.FollowRepositoryMock{}

	var UserProducer messaging.UserProducer = &mock.UserProducerMock{}
	var NotifProducer messaging.NotifProducer = &mock.NotifProducerMock{}
	var EmailProducer messaging.EmailProducer = &mock.EmailProducerMock{}

	var S3Client storage.S3Client = &mock.S3ClientMock{}
	var EmailSender email.Sender = &mock.SenderMock{}
	var UserCache cache.UserCache = &mock.UserCacheMock{}
	var NotifUsecase notifusecase.NotifUsecase = &mock.NotifUsecaseMock{}

	u := userusecase.NewUserUsecase(Config, DB, UserRepository, UserStatRepository, FollowRepository, UserProducer, NotifProducer, EmailProducer, S3Client, EmailSender, UserCache, NotifUsecase)

	require.NotEmpty(t, u)
}

func TestUserUsecaseImpl_VerifyEmail_Success(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	userRepository := &mock.UserRepositoryMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		UserRepository: userRepository,
		UserCache:      newUserCacheMock(t),
	}

	// ------------------------------------------------------- //

	var updated *entity.User
	userRepository.FindByVerificationTokenFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, token string) error {
		require.Equal(t, "token-123", token)
		user.ID = 7
		user.VerificationToken = "token-123"
		future := time.Now().Add(time.Hour)
		user.VerificationTokenExpiresAt = &future
		return nil
	}
	userRepository.UpdateFunc = func(ctx context.Context, db *gorm.DB, user *entity.User) error {
		updated = user
		return nil
	}

	// ------------------------------------------------------- //

	err := u.VerifyEmail(context.Background(), dto.VerifyEmailRequest{Token: "token-123"})

	// ------------------------------------------------------- //

	require.Nil(t, err)
	require.NotNil(t, updated)
	require.NotNil(t, updated.EmailVerifiedAt)
}

func TestUserUsecaseImpl_VerifyEmail_Success_AlreadyVerified(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	userRepository := &mock.UserRepositoryMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		UserRepository: userRepository,
		UserCache:      newUserCacheMock(t),
	}

	// ------------------------------------------------------- //

	now := time.Now()
	updateCalled := false
	userRepository.FindByVerificationTokenFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, token string) error {
		user.ID = 7
		user.EmailVerifiedAt = &now
		future := now.Add(time.Hour)
		user.VerificationTokenExpiresAt = &future
		return nil
	}
	userRepository.UpdateFunc = func(ctx context.Context, db *gorm.DB, user *entity.User) error {
		updateCalled = true
		return nil
	}

	// ------------------------------------------------------- //

	err := u.VerifyEmail(context.Background(), dto.VerifyEmailRequest{Token: "token-123"})

	// ------------------------------------------------------- //

	require.Nil(t, err)
	require.False(t, updateCalled)
}

func TestUserUsecaseImpl_VerifyEmail_Fail_ValidateStruct(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		UserRepository: &mock.UserRepositoryMock{},
		UserCache:      newUserCacheMock(t),
	}

	err := u.VerifyEmail(context.Background(), dto.VerifyEmailRequest{Token: ""})

	require.NotNil(t, err)
}

func TestUserUsecaseImpl_VerifyEmail_Fail_NotFound(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	userRepository := &mock.UserRepositoryMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		UserRepository: userRepository,
		UserCache:      newUserCacheMock(t),
	}

	userRepository.FindByVerificationTokenFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, token string) error {
		return gorm.ErrRecordNotFound
	}

	err := u.VerifyEmail(context.Background(), dto.VerifyEmailRequest{Token: "missing"})

	require.NotNil(t, err)
}

func TestUserUsecaseImpl_VerifyEmail_RejectsExpiredToken(t *testing.T) {
	u, repo := newVerifyEmailUsecase(t)

	repo.FindByVerificationTokenFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, token string) error {
		user.ID = 1
		user.VerificationToken = token
		past := time.Now().Add(-time.Minute)
		user.VerificationTokenExpiresAt = &past
		return nil
	}

	err := u.VerifyEmail(context.Background(), dto.VerifyEmailRequest{Token: "abc"})
	require.Error(t, err)
	assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestUserUsecaseImpl_VerifyEmail_KeepsTokenOnSuccess(t *testing.T) {
	u, repo := newVerifyEmailUsecase(t)

	future := time.Now().Add(time.Hour)
	repo.FindByVerificationTokenFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, token string) error {
		user.ID = 1
		user.VerificationToken = token
		user.VerificationTokenExpiresAt = &future
		return nil
	}

	var saved entity.User
	repo.UpdateFunc = func(ctx context.Context, db *gorm.DB, user *entity.User) error {
		saved = *user
		return nil
	}

	err := u.VerifyEmail(context.Background(), dto.VerifyEmailRequest{Token: "abc"})
	require.NoError(t, err)
	assert.Equal(t, "abc", saved.VerificationToken)
	assert.Equal(t, &future, saved.VerificationTokenExpiresAt)
	assert.NotNil(t, saved.EmailVerifiedAt)
}

func TestUserUsecaseImpl_VerifyEmail_AlreadyVerifiedWithExpiredTokenSucceeds(t *testing.T) {
	u, repo := newVerifyEmailUsecase(t)

	now := time.Now()
	updateCalled := false
	repo.FindByVerificationTokenFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, token string) error {
		user.ID = 1
		user.VerificationToken = token
		past := now.Add(-time.Hour)
		user.VerificationTokenExpiresAt = &past
		user.EmailVerifiedAt = &now
		return nil
	}
	repo.UpdateFunc = func(ctx context.Context, db *gorm.DB, user *entity.User) error {
		updateCalled = true
		return nil
	}

	err := u.VerifyEmail(context.Background(), dto.VerifyEmailRequest{Token: "abc"})
	require.NoError(t, err)
	assert.False(t, updateCalled)
}

func newVerifyUsecase(t *testing.T) (*userusecase.UserUsecaseImpl, *mock.UserRepositoryMock) {
	t.Helper()

	gormDB, _ := newFakeDB(t)
	repo := &mock.UserRepositoryMock{}

	cfg := config.NewConfig()
	cfg.SetAuthJWTSecret("test-secret")
	cfg.SetAuthJWTIssuer("test-issuer")
	cfg.SetAuthJWTExpireSeconds(60)

	u := &userusecase.UserUsecaseImpl{
		Config:         cfg,
		DB:             gormDB,
		UserRepository: repo,
		UserCache:      newUserCacheMock(t),
	}

	return u, repo
}

func newSignedToken(t *testing.T, cfg *config.Config, userID int64) string {
	t.Helper()

	now := time.Now()
	claims := jwt.RegisteredClaims{
		Subject:   strconv.FormatInt(userID, 10),
		Issuer:    cfg.GetAuthJWTIssuer(),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(time.Minute)),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(cfg.GetAuthJWTSecret()))
	require.NoError(t, err)
	return tokenString
}

func newSignedTokenWithVersion(t *testing.T, cfg *config.Config, userID int64, ver int64) string {
	t.Helper()

	now := time.Now()
	claims := jwt.MapClaims{
		"sub": strconv.FormatInt(userID, 10),
		"iss": cfg.GetAuthJWTIssuer(),
		"iat": now.Unix(),
		"exp": now.Add(time.Minute).Unix(),
		"ver": ver,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(cfg.GetAuthJWTSecret()))
	require.NoError(t, err)
	return signed
}

func TestUserUsecaseImpl_Verify_Success(t *testing.T) {
	u, repo := newVerifyUsecase(t)

	tokenString := newSignedToken(t, u.Config, 1)

	req := &dto.VerifyUserRequest{
		Token: tokenString,
	}

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, id int64) error {
		entityMoqParam.ID = id
		return nil
	}

	res, err := u.Verify(context.Background(), *req)

	require.NoError(t, err)
	require.Equal(t, dto.UserAuth{ID: 1}, res)
}

func TestUserUsecaseImpl_Verify_CachesAuthViewWithoutPassword(t *testing.T) {
	u, repo := newVerifyUsecase(t)

	var cached *dto.UserAuth
	u.UserCache = &mock.UserCacheMock{
		GetFunc: func(ctx context.Context, id int64) (*dto.UserAuth, error) { return nil, nil },
		SetFunc: func(ctx context.Context, userAuth *dto.UserAuth) error {
			cached = userAuth
			return nil
		},
		DeleteFunc: func(ctx context.Context, id int64) error { return nil },
	}

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		user.ID = id
		user.Username = "user1"
		user.Password = "$2a$10$hash"
		user.TokenVersion = 3
		return nil
	}

	_, err := u.Verify(context.Background(), dto.VerifyUserRequest{Token: newSignedTokenWithVersion(t, u.Config, 1, 3)})
	require.NoError(t, err)
	require.NotNil(t, cached)
	assert.Equal(t, int64(3), cached.TokenVersion)
	assert.Equal(t, "user1", cached.Username)
}

func TestUserUsecaseImpl_Verify_ValidateStruct(t *testing.T) {
	u, repo := newVerifyUsecase(t)

	req := &dto.VerifyUserRequest{
		Token: "",
	}

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, id int64) error {
		return nil
	}

	res, err := u.Verify(context.Background(), *req)

	require.Equal(t, dto.UserAuth{}, res)
	require.NotNil(t, err)
	var verrs validator.ValidationErrors
	require.ErrorAs(t, err, &verrs)
}

func TestUserUsecaseImpl_Verify_ParseAccessToken(t *testing.T) {
	u, repo := newVerifyUsecase(t)

	req := &dto.VerifyUserRequest{
		Token: "invalid-token",
	}

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, id int64) error {
		return nil
	}

	res, err := u.Verify(context.Background(), *req)

	require.Equal(t, dto.UserAuth{}, res)
	require.NotNil(t, err)
}

func TestUserUsecaseImpl_Verify_FindByID(t *testing.T) {
	u, repo := newVerifyUsecase(t)

	tokenString := newSignedToken(t, u.Config, 1)

	req := &dto.VerifyUserRequest{
		Token: tokenString,
	}

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, id int64) error {
		return assert.AnError
	}

	res, err := u.Verify(context.Background(), *req)

	require.Equal(t, dto.UserAuth{}, res)
	require.NotNil(t, err)
	require.ErrorIs(t, err, assert.AnError)
}

func TestUserUsecaseImpl_Verify_RejectsStaleTokenVersion(t *testing.T) {
	u, repo := newVerifyUsecase(t)

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		user.ID = id
		user.TokenVersion = 2 // token was signed with version 1
		return nil
	}

	_, err := u.Verify(context.Background(), dto.VerifyUserRequest{Token: newSignedTokenWithVersion(t, u.Config, 1, 1)})
	require.Error(t, err)
	assert.Equal(t, http.StatusUnauthorized, errkit.GetHTTPError(err).HTTPCode)
}

func TestUserUsecaseImpl_Verify_RejectsSoftDeletedUser(t *testing.T) {
	u, repo := newVerifyUsecase(t)

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		user.ID = id
		user.DeletedAt = gorm.DeletedAt{Time: time.Now(), Valid: true}
		return nil
	}

	_, err := u.Verify(context.Background(), dto.VerifyUserRequest{Token: newSignedTokenWithVersion(t, u.Config, 1, 0)})
	require.Error(t, err)
	assert.Equal(t, http.StatusUnauthorized, errkit.GetHTTPError(err).HTTPCode)
}
