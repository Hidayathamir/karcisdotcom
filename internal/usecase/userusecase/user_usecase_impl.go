package userusecase

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/converter"
	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/internal/outbound/repository"
	"github.com/Hidayathamir/karcisdotcom/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/karcisdotcom/pkg/errkit"
	"github.com/Hidayathamir/karcisdotcom/pkg/logkit"
	"github.com/Hidayathamir/karcisdotcom/pkg/validatorkit"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func (u *UserUsecaseImpl) BatchUpdateUserFollowStats(ctx context.Context, req dto.BatchUpdateUserFollowStatsRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).BatchUpdateUserFollowStats")
	}

	for _, v := range req.UserIncreaseFollowerFollowingCountList {
		err = u.reconcileFollowStats(ctx, v)
		if err != nil {
			logkit.Logger.WithContext(ctx).WithError(err).WithField("v", v).Warn()
			return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).BatchUpdateUserFollowStats")
		}
	}

	return nil
}

// reconcileFollowStats sets user_stats to the number of active follow rows
// instead of applying the event's delta verbatim: a duplicated, replayed or
// lost event then cannot drift the counters away from the follows table.
func (u *UserUsecaseImpl) reconcileFollowStats(ctx context.Context, v dto.UserIncreaseFollowerFollowingCount) error {
	if !v.HasFollowerCount() && !v.HasFollowingCount() {
		logkit.Logger.WithContext(ctx).WithField("v", v).Warn("no follower count or following count to reconcile")
		return nil
	}

	userStat := entity.UserStat{}
	err := u.UserStatRepository.FindByUserID(ctx, u.DB, &userStat, v.UserID)
	if err != nil {
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).reconcileFollowStats")
	}

	var followerDelta, followingDelta int

	if v.HasFollowerCount() {
		followerList := entity.FollowList{}
		// A negative limit means no limit; the row count itself is the truth.
		err = u.FollowRepository.FindFollowersByFollowingID(ctx, u.DB, &followerList, v.UserID, time.Time{}, 0, -1)
		if err != nil {
			return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).reconcileFollowStats")
		}
		followerDelta = len(followerList) - userStat.FollowerCount
	}

	if v.HasFollowingCount() {
		followingList := entity.FollowList{}
		err = u.FollowRepository.FindFollowingsByFollowerID(ctx, u.DB, &followingList, v.UserID, time.Time{}, 0, -1)
		if err != nil {
			return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).reconcileFollowStats")
		}
		followingDelta = len(followingList) - userStat.FollowingCount
	}

	switch {
	case followerDelta != 0 && followingDelta != 0:
		err = u.UserStatRepository.IncrementFollowerCountAndFollowingCountByID(ctx, u.DB, v.UserID, followerDelta, followingDelta)
	case followerDelta != 0:
		err = u.UserStatRepository.IncrementFollowerCountByID(ctx, u.DB, v.UserID, followerDelta)
	case followingDelta != 0:
		err = u.UserStatRepository.IncrementFollowingCountByID(ctx, u.DB, v.UserID, followingDelta)
	default:
		return nil
	}
	if err != nil {
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).reconcileFollowStats")
	}

	return nil
}

const verificationTokenTTL = 24 * time.Hour

// registerConflictMessage is deliberately blind to which unique constraint
// collided: a caller that can tell "username taken" from "email taken" from a
// plain success turns registration into a free account-existence oracle.
const registerConflictMessage = "registration conflict"

func (u *UserUsecaseImpl) Create(ctx context.Context, req dto.RegisterUserRequest) (dto.UserResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Create")
	}

	password, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Create")
	}

	token, err := generateVerificationToken()
	if err != nil {
		return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Create")
	}

	user := entity.User{}
	converter.DtoRegisterUserRequestToEntityUser(req, &user, string(password))
	expiresAt := time.Now().Add(verificationTokenTTL)
	user.VerificationToken = token
	user.VerificationTokenExpiresAt = &expiresAt

	// The user row and its verification event commit together, so registration
	// never succeeds without an email on the way, and vice versa.
	err = u.DB.Transaction(func(tx *gorm.DB) error {
		err := u.UserRepository.Create(ctx, tx, &user)
		if err != nil {
			return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Create")
		}

		event := dto.EmailVerificationEvent{
			UserID: user.ID,
			Email:  user.Email,
			Name:   user.Name,
			Token:  user.VerificationToken,
		}
		err = u.EmailProducer.SendVerificationEmail(ctx, tx, &event)
		if err != nil {
			return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Create")
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			err = newRegisterConflictError()
		}
		return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Create")
	}

	res := dto.UserResponse{}
	converter.EntityUserToDtoUserResponse(user, &res)

	return res, nil
}

// generateVerificationToken returns a 32-byte random token, hex encoded. The
// value is unguessable and short enough to travel in a URL.
func generateVerificationToken() (string, error) {
	buf := make([]byte, 32)
	_, err := rand.Read(buf)
	if err != nil {
		return "", errkit.AddFuncName(err, "userusecase.generateVerificationToken")
	}
	return hex.EncodeToString(buf), nil
}

// newRegisterConflictError builds the single conflict response used for both a
// taken username and a taken email. It carries neither the driver message nor
// the constraint name, so the two cases are indistinguishable to the caller.
func newRegisterConflictError() error {
	return errkit.WrapE(
		errors.New(registerConflictMessage),
		&errkit.HTTPError{HTTPCode: http.StatusConflict, Message: registerConflictMessage},
	)
}

func (u *UserUsecaseImpl) Current(ctx context.Context, req dto.GetUserRequest) (dto.UserResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Current")
	}

	cachedUserAuth, err := u.UserCache.Get(ctx, req.ID)
	if err == nil && cachedUserAuth != nil {
		res := dto.UserResponse{}
		converter.DtoUserAuthToDtoUserResponse(*cachedUserAuth, &res)
		return res, nil
	}

	user := entity.User{}
	err = u.UserRepository.FindByID(ctx, u.DB, &user, req.ID)
	if err != nil {
		return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Current")
	}

	userAuth := dto.UserAuth{}
	converter.EntityUserToDtoUserAuth(user, &userAuth)

	err = u.UserCache.Set(ctx, &userAuth)
	logkit.LogIfErr(err)

	res := dto.UserResponse{}
	converter.EntityUserToDtoUserResponse(user, &res)

	return res, nil
}

func (u *UserUsecaseImpl) Follow(ctx context.Context, req dto.FollowUserRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Follow")
	}

	userAuth := ctxuserauth.Get(ctx)

	// FollowUserRequest carries no validate tags, so the guard against a zero or
	// negative target has to be explicit or it reaches the foreign key as a 500.
	if req.FollowingID <= 0 {
		err := errors.New("following id is required")
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Follow")
	}
	if req.FollowingID == userAuth.ID {
		err := errors.New("cannot follow yourself")
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Follow")
	}

	// Load the target so an unknown user is a 404 instead of an unmasked 500
	// raised by the foreign key.
	followingUser := entity.User{}
	err = u.UserRepository.FindByID(ctx, u.DB, &followingUser, req.FollowingID)
	if err != nil {
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Follow")
	}

	follow := entity.Follow{}
	converter.DtoFollowUserRequestToEntityFollow(ctx, req, &follow)

	event := dto.UserFollowedEvent{}
	converter.EntityFollowToDtoUserFollowedEvent(follow, &event)

	err = u.DB.Transaction(func(tx *gorm.DB) error {
		err := u.FollowRepository.Create(ctx, tx, &follow)
		if errors.Is(err, repository.ErrAlreadyExists) {
			// Already following: nothing was inserted, so publishing the counter
			// event would inflate the stats a second time for one edge.
			return nil
		}
		if err != nil {
			return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Follow")
		}

		err = u.UserProducer.SendUserFollowed(ctx, tx, &event)
		if err != nil {
			return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Follow")
		}

		return nil
	})
	if err != nil {
		return err
	}

	return nil
}

func (u *UserUsecaseImpl) GetFollowers(ctx context.Context, req dto.FollowersRequest) (dto.FollowersResponse, error) {
	cursor, hasCursor, err := req.Page.DecodeCursor()
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.FollowersResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).GetFollowers")
	}

	var cursorCreatedAt time.Time
	var cursorID int64
	if hasCursor {
		cursorCreatedAt = cursor.CreatedAt
		cursorID = cursor.ID
	}

	limit := req.Page.NormalizedLimit()

	// fetch one extra row to know whether a further page exists.
	followList := entity.FollowList{}
	err = u.FollowRepository.FindFollowersByFollowingID(ctx, u.DB, &followList, req.UserID, cursorCreatedAt, cursorID, limit+1)
	if err != nil {
		return dto.FollowersResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).GetFollowers")
	}

	hasMore := len(followList) > limit
	if hasMore {
		followList = followList[:limit]
	}

	var lastCreatedAt time.Time
	var lastID int64
	if len(followList) > 0 {
		last := followList[len(followList)-1]
		lastCreatedAt = last.CreatedAt
		lastID = last.ID
	}

	followerIDs := make([]int64, 0, len(followList))
	for _, follow := range followList {
		followerIDs = append(followerIDs, follow.FollowerID)
	}

	userList := entity.UserList{}
	if len(followerIDs) > 0 {
		err = u.UserRepository.FindByIDs(ctx, u.DB, &userList, followerIDs)
		if err != nil {
			return dto.FollowersResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).GetFollowers")
		}
	}

	// FindByIDs does not preserve input order; reorder to match the follow page.
	userByID := make(map[int64]entity.User, len(userList))
	for _, user := range userList {
		userByID[user.ID] = user
	}
	ordered := entity.UserList{}
	for _, id := range followerIDs {
		if user, ok := userByID[id]; ok {
			ordered = append(ordered, user)
		}
	}

	res := dto.PublicUserResponseList{}
	converter.EntityUserListToDtoPublicUserResponseList(ordered, &res)

	return dto.PageFrom(res, hasMore, lastCreatedAt, lastID), nil
}

func (u *UserUsecaseImpl) GetFollowings(ctx context.Context, req dto.FollowingsRequest) (dto.FollowingsResponse, error) {
	cursor, hasCursor, err := req.Page.DecodeCursor()
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.FollowingsResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).GetFollowings")
	}

	var cursorCreatedAt time.Time
	var cursorID int64
	if hasCursor {
		cursorCreatedAt = cursor.CreatedAt
		cursorID = cursor.ID
	}

	limit := req.Page.NormalizedLimit()

	// fetch one extra row to know whether a further page exists.
	followList := entity.FollowList{}
	err = u.FollowRepository.FindFollowingsByFollowerID(ctx, u.DB, &followList, req.UserID, cursorCreatedAt, cursorID, limit+1)
	if err != nil {
		return dto.FollowingsResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).GetFollowings")
	}

	hasMore := len(followList) > limit
	if hasMore {
		followList = followList[:limit]
	}

	var lastCreatedAt time.Time
	var lastID int64
	if len(followList) > 0 {
		last := followList[len(followList)-1]
		lastCreatedAt = last.CreatedAt
		lastID = last.ID
	}

	followingIDs := make([]int64, 0, len(followList))
	for _, follow := range followList {
		followingIDs = append(followingIDs, follow.FollowingID)
	}

	userList := entity.UserList{}
	if len(followingIDs) > 0 {
		err = u.UserRepository.FindByIDs(ctx, u.DB, &userList, followingIDs)
		if err != nil {
			return dto.FollowingsResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).GetFollowings")
		}
	}

	// FindByIDs does not preserve input order; reorder to match the follow page.
	userByID := make(map[int64]entity.User, len(userList))
	for _, user := range userList {
		userByID[user.ID] = user
	}
	ordered := entity.UserList{}
	for _, id := range followingIDs {
		if user, ok := userByID[id]; ok {
			ordered = append(ordered, user)
		}
	}

	res := dto.PublicUserResponseList{}
	converter.EntityUserListToDtoPublicUserResponseList(ordered, &res)

	return dto.PageFrom(res, hasMore, lastCreatedAt, lastID), nil
}

func (u *UserUsecaseImpl) GetProfile(ctx context.Context, req dto.GetProfileRequest) (dto.ProfileResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ProfileResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).GetProfile")
	}

	user := entity.User{}
	err = u.UserRepository.FindByID(ctx, u.DB, &user, req.ID)
	if err != nil {
		return dto.ProfileResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).GetProfile")
	}

	userStat := entity.UserStat{}
	err = u.UserStatRepository.FindByUserID(ctx, u.DB, &userStat, req.ID)
	if err != nil {
		return dto.ProfileResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).GetProfile")
	}

	res := dto.ProfileResponse{}
	converter.EntityUserAndUserStatToDtoProfileResponse(user, userStat, &res)

	return res, nil
}

type accessTokenClaims struct {
	Ver int64 `json:"ver"`
	jwt.RegisteredClaims
}

func (u *UserUsecaseImpl) signAccessToken(_ context.Context, user entity.User) (string, error) {
	secret := u.Config.GetAuthJWTSecret()
	if secret == "" {
		err := fmt.Errorf("jwt secret is not configured")
		err = errkit.SetCode(err, http.StatusInternalServerError)
		return "", errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).signAccessToken")
	}

	expireSeconds := u.Config.GetAuthJWTExpireSeconds()
	if expireSeconds <= 0 {
		err := fmt.Errorf("jwt expire seconds must be greater than zero")
		err = errkit.SetCode(err, http.StatusInternalServerError)
		return "", errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).signAccessToken")
	}

	issuer := u.Config.GetAuthJWTIssuer()
	now := time.Now()
	claims := accessTokenClaims{
		Ver: user.TokenVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(user.ID, 10),
			Issuer:    issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(expireSeconds) * time.Second)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		err = errkit.SetCode(err, http.StatusInternalServerError)
		return "", errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).signAccessToken")
	}

	return tokenString, nil
}

func (u *UserUsecaseImpl) parseAccessToken(_ context.Context, tokenString string) (int64, int64, error) {
	if tokenString == "" {
		err := fmt.Errorf("token is empty")
		err = errkit.SetCode(err, http.StatusUnauthorized)
		return 0, 0, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).parseAccessToken")
	}

	secret := u.Config.GetAuthJWTSecret()
	if secret == "" {
		err := fmt.Errorf("jwt secret is not configured")
		err = errkit.SetCode(err, http.StatusInternalServerError)
		return 0, 0, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).parseAccessToken")
	}

	claims := &accessTokenClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(secret), nil
	})
	if err != nil {
		err = errkit.SetCode(err, http.StatusUnauthorized)
		return 0, 0, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).parseAccessToken")
	}

	if !token.Valid {
		err := fmt.Errorf("token is invalid")
		err = errkit.SetCode(err, http.StatusUnauthorized)
		return 0, 0, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).parseAccessToken")
	}

	if claims.Subject == "" {
		err := fmt.Errorf("token subject is empty")
		err = errkit.SetCode(err, http.StatusUnauthorized)
		return 0, 0, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).parseAccessToken")
	}

	userID, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusUnauthorized)
		return 0, 0, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).parseAccessToken")
	}

	return userID, claims.Ver, nil
}

// dummyPasswordHash is compared against when the username does not exist, so a
// miss costs the same as a wrong password. Without it, response time reveals
// which usernames are registered.
var dummyPasswordHash = func() []byte {
	hash, err := bcrypt.GenerateFromPassword([]byte("timing-equalizer-not-a-real-password"), bcrypt.DefaultCost)
	if err != nil {
		panic(err)
	}
	return hash
}()

func (u *UserUsecaseImpl) Login(ctx context.Context, req dto.LoginUserRequest) (dto.UserLoginResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.UserLoginResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Login")
	}

	user := entity.User{}
	err = u.UserRepository.FindByUsername(ctx, u.DB, &user, req.Username)
	if err != nil {
		_ = bcrypt.CompareHashAndPassword(dummyPasswordHash, []byte(req.Password))

		err = errkit.SetMessage(errkit.SetCode(errors.New("invalid credentials"), http.StatusUnauthorized), "invalid credentials")
		return dto.UserLoginResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Login")
	}

	err = user.ValidatePassword(req.Password)
	if err != nil {
		err = errkit.SetMessage(errkit.SetCode(errors.New("invalid credentials"), http.StatusUnauthorized), "invalid credentials")
		return dto.UserLoginResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Login")
	}

	// Off by default so the template works out of the box; when enabled, the
	// verification email stops being decorative.
	if u.Config.GetAuthEnforceEmailVerification() && !user.IsEmailVerified() {
		err := errors.New("email is not verified")
		err = errkit.SetMessage(errkit.SetCode(err, http.StatusForbidden), "email is not verified")
		return dto.UserLoginResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Login")
	}

	token, err := u.signAccessToken(ctx, user)
	if err != nil {
		return dto.UserLoginResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Login")
	}

	res := dto.UserLoginResponse{}
	converter.EntityUserToDtoUserLoginResponse(user, &res)
	res.Token = token

	return res, nil
}

func (u *UserUsecaseImpl) NotifyUserBeingFollowed(ctx context.Context, req dto.NotifyUserBeingFollowedRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).NotifyUserBeingFollowed")
	}
	notifReq := dto.NotifyRequest{
		UserID:  req.FollowingID,
		ActorID: req.FollowerID,
		Type:    entity.NotificationTypeFollow,
	}
	err = u.NotifUsecase.Notify(ctx, notifReq)
	if err != nil {
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).NotifyUserBeingFollowed")
	}
	return nil
}

// SendEmailVerification is the Kafka consumer entry point for the
// email.verification topic. It maps the event to a sender request; the actual
// provider call lives behind the outbound email.Sender interface.
func (u *UserUsecaseImpl) SendEmailVerification(ctx context.Context, req dto.EmailVerificationEvent) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).SendEmailVerification")
	}

	sendReq := dto.SendVerificationEmailRequest{}
	converter.DtoEmailVerificationEventToDtoSendVerificationEmailRequest(req, &sendReq)

	err = u.EmailSender.SendVerificationEmail(ctx, sendReq)
	if err != nil {
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).SendEmailVerification")
	}

	return nil
}

func (u *UserUsecaseImpl) Unfollow(ctx context.Context, req dto.UnfollowUserRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Unfollow")
	}

	userAuth := ctxuserauth.Get(ctx)

	event := dto.UserFollowedEvent{
		FollowerID:  userAuth.ID,
		FollowingID: req.FollowingID,
	}

	err = u.DB.Transaction(func(tx *gorm.DB) error {
		deleted, err := u.FollowRepository.DeleteByFollowerIDAndFollowingID(ctx, tx, userAuth.ID, req.FollowingID)
		if err != nil {
			return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Unfollow")
		}
		if deleted == 0 {
			err := errors.New("follow not found")
			err = errkit.SetCode(err, http.StatusNotFound)
			return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Unfollow")
		}

		// One decrement per row actually removed: rows left over from before the
		// active-edge unique index can be more than one, and a single decrement
		// would leave the stats permanently inflated.
		event.Count = -int(deleted)

		err = u.UserProducer.SendUserFollowed(ctx, tx, &event)
		if err != nil {
			return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Unfollow")
		}

		return nil
	})
	if err != nil {
		return err
	}

	return nil
}

func (u *UserUsecaseImpl) Update(ctx context.Context, req dto.UpdateUserRequest) (dto.UserResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Update")
	}

	// An empty string clears the photo; a non-empty one must be an absolute
	// http(s) URL, which is what the presigned upload flow hands back.
	if req.AvatarURL != nil && *req.AvatarURL != "" {
		parsed, parseErr := url.Parse(*req.AvatarURL)
		if parseErr != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
			err := errors.New("avatar_url must be an absolute http(s) URL")
			err = errkit.SetMessage(errkit.SetCode(err, http.StatusBadRequest), "avatar_url must be an absolute http(s) URL")
			return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Update")
		}
	}

	user := entity.User{}
	err = u.UserRepository.FindByID(ctx, u.DB, &user, req.ID)
	if err != nil {
		return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Update")
	}

	var password string
	if req.Password != "" {
		if req.CurrentPassword == "" {
			err := errors.New("current password is required to change password")
			err = errkit.SetMessage(errkit.SetCode(err, http.StatusBadRequest), "current password is required")
			return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Update")
		}

		if err := user.ValidatePassword(req.CurrentPassword); err != nil {
			err = errkit.SetMessage(errkit.SetCode(errors.New("invalid current password"), http.StatusUnauthorized), "invalid current password")
			return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Update")
		}

		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Update")
		}
		password = string(hashedPassword)
		user.TokenVersion++
	}

	converter.DtoUpdateUserRequestToEntityUser(req, &user, password)

	err = u.UserRepository.Update(ctx, u.DB, &user)
	if err != nil {
		return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Update")
	}

	err = u.UserCache.Delete(ctx, req.ID)
	logkit.LogIfErr(err)

	res := dto.UserResponse{}
	converter.EntityUserToDtoUserResponse(user, &res)

	return res, nil
}

func (u *UserUsecaseImpl) Verify(ctx context.Context, req dto.VerifyUserRequest) (dto.UserAuth, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.UserAuth{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Verify")
	}

	userID, tokenVersion, err := u.parseAccessToken(ctx, req.Token)
	if err != nil {
		return dto.UserAuth{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Verify")
	}

	userAuth := dto.UserAuth{}
	cachedUserAuth, err := u.UserCache.Get(ctx, userID)
	if err == nil && cachedUserAuth != nil {
		userAuth = *cachedUserAuth
	} else {
		user := entity.User{}
		err = u.UserRepository.FindByID(ctx, u.DB, &user, userID)
		if err != nil {
			return dto.UserAuth{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Verify")
		}

		converter.EntityUserToDtoUserAuth(user, &userAuth)

		err = u.UserCache.Set(ctx, &userAuth)
		logkit.LogIfErr(err)
	}

	if userAuth.DeletedAt.Valid {
		err := errors.New("user is deleted")
		err = errkit.SetCode(err, http.StatusUnauthorized)
		return dto.UserAuth{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Verify")
	}
	if userAuth.TokenVersion != tokenVersion {
		err := errors.New("token has been revoked")
		err = errkit.SetCode(err, http.StatusUnauthorized)
		return dto.UserAuth{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Verify")
	}

	return userAuth, nil
}

func (u *UserUsecaseImpl) VerifyEmail(ctx context.Context, req dto.VerifyEmailRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).VerifyEmail")
	}

	user := entity.User{}
	err = u.UserRepository.FindByVerificationToken(ctx, u.DB, &user, req.Token)
	if err != nil {
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).VerifyEmail")
	}

	// Idempotent: a second confirm with the same link is a no-op success, even
	// after the TTL has passed — the account is already verified.
	if user.IsEmailVerified() {
		return nil
	}

	if user.VerificationTokenExpiresAt == nil || user.VerificationTokenExpiresAt.Before(time.Now()) {
		err := errors.New("verification link is expired or invalid")
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).VerifyEmail")
	}

	now := time.Now()
	user.EmailVerifiedAt = &now
	err = u.UserRepository.Update(ctx, u.DB, &user)
	if err != nil {
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).VerifyEmail")
	}

	// The cached auth view is now stale (it does not carry email state anyway);
	// drop it so the next request reloads the row.
	err = u.UserCache.Delete(ctx, user.ID)
	logkit.LogIfErr(err)

	return nil
}
