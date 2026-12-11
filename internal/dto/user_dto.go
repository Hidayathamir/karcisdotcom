package dto

import (
	"strconv"
	"time"

	"gorm.io/gorm"
)

type UserResponse struct {
	ID              int64      `json:"id"`
	Username        string     `json:"username"`
	Name            string     `json:"name"`
	AvatarURL       string     `json:"avatar_url"`
	Bio             string     `json:"bio"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type VerifyUserRequest struct {
	Token string `validate:"required"`
}

type RegisterUserRequest struct {
	Username string `json:"username" validate:"required,max=100"`
	Password string `json:"password" validate:"required,min=12,max=100"`
	Name     string `json:"name"     validate:"required,max=100"`
	Email    string `json:"email"    validate:"required,email,max=255"`
}

// VerifyEmailRequest is the input for GET /api/users/_verify_email. The token
// is the value emailed to the user at registration.
type VerifyEmailRequest struct {
	Token string `json:"token" validate:"required"`
}

// EmailVerificationEvent is published to Kafka when a user registers. The
// consumer turns it into the actual verification email.
type EmailVerificationEvent struct {
	UserID int64  `json:"user_id" validate:"required"`
	Email  string `json:"email"   validate:"required,email"`
	Name   string `json:"name"`
	Token  string `json:"token"   validate:"required"`
}

type UpdateUserRequest struct {
	ID       int64  `json:"-"        validate:"required"`
	Password string `json:"password" validate:"omitempty,min=12,max=100"`
	// CurrentPassword is the caller's existing password, required whenever
	// Password is set: without it a stolen bearer token permanently takes over
	// the account, since there is no password-reset flow to recover from it.
	CurrentPassword string `json:"current_password" validate:"max=100"`
	Name            string `json:"name"             validate:"max=100"`
	// AvatarURL is the profile photo. Omit it to keep the current photo; send an
	// empty string to clear it. It is the URL returned by the presigned upload
	// flow (POST /api/images), so the bytes upload straight to S3 and no image
	// post is created.
	AvatarURL *string `json:"avatar_url" validate:"omitempty,max=2048"`
	// Bio is the profile bio. Omit it to keep the current bio; send an empty
	// string to clear it. Instagram-style limit.
	Bio *string `json:"bio" validate:"omitempty,max=150"`
}

type LoginUserRequest struct {
	Username string `json:"username" validate:"required,max=100"`
	Password string `json:"password" validate:"required,max=100"`
}

type UserLoginResponse struct {
	ID        int64     `json:"id"`
	Username  string    `json:"username"`
	Name      string    `json:"name"`
	AvatarURL string    `json:"avatar_url"`
	Token     string    `json:"token"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type LogoutUserRequest struct {
	ID int64 `json:"id" validate:"required"`
}

type GetUserRequest struct {
	ID int64 `json:"id" validate:"required"`
}

// ProfileResponse is the public profile for GET /api/users/:id.
type ProfileResponse struct {
	ID             int64  `json:"id"`
	Username       string `json:"username"`
	Name           string `json:"name"`
	AvatarURL      string `json:"avatar_url"`
	Bio            string `json:"bio"`
	FollowerCount  int    `json:"follower_count"`
	FollowingCount int    `json:"following_count"`
}

// GetProfileRequest is the input for GET /api/users/:id.
type GetProfileRequest struct {
	ID int64 `json:"id" validate:"required"`
}

type UserResponseList []UserResponse

// PublicUserResponse is the public projection of a user, used where one user
// appears inside another user's data. It must never carry private account
// fields such as email or the verification token.
type PublicUserResponse struct {
	ID        int64     `json:"id"`
	Username  string    `json:"username"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type PublicUserResponseList []PublicUserResponse

// FollowersRequest is the input for GET /api/users/:id/followers. The target
// user comes from the path; Page carries the cursor pagination input.
type FollowersRequest struct {
	UserID int64
	Page   PageRequest
}

// FollowersResponse is a page of the target user's followers.
type FollowersResponse = CursorPage[PublicUserResponseList]

// FollowingsRequest is the input for GET /api/users/:id/following. The target
// user comes from the path; Page carries the cursor pagination input.
type FollowingsRequest struct {
	UserID int64
	Page   PageRequest
}

// FollowingsResponse is a page of the users the target user follows.
type FollowingsResponse = CursorPage[PublicUserResponseList]

type FollowUserRequest struct {
	FollowingID int64 `json:"following_id"`
}

// UnfollowUserRequest is the input for DELETE /api/users/:id/follow. The
// follower comes from the auth context.
type UnfollowUserRequest struct {
	FollowingID int64 `json:"-" validate:"required"`
}

type NotifyUserBeingFollowedRequest struct {
	FollowerID  int64
	FollowingID int64
}

type BatchUpdateUserFollowStatsRequest struct {
	UserIncreaseFollowerFollowingCountList UserIncreaseFollowerFollowingCountList
}

type UserIncreaseFollowerFollowingCount struct {
	UserID         int64
	FollowerCount  int
	FollowingCount int
}

func (u UserIncreaseFollowerFollowingCount) HasFollowerCount() bool {
	return u.FollowerCount != 0
}

func (u UserIncreaseFollowerFollowingCount) HasFollowingCount() bool {
	return u.FollowingCount != 0
}

func (u UserIncreaseFollowerFollowingCount) HasFollowerCountAndFollowingCount() bool {
	return u.HasFollowerCount() && u.HasFollowingCount()
}

type UserIncreaseFollowerFollowingCountList []UserIncreaseFollowerFollowingCount

type UserFollowedEvent struct {
	ID          int64          `json:"id"`
	FollowerID  int64          `json:"follower_id"`
	FollowingID int64          `json:"following_id"`
	Count       int            `json:"count"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"deleted_at"`
}

func (u *UserFollowedEvent) GetID() string {
	return strconv.FormatInt(u.ID, 10)
}
