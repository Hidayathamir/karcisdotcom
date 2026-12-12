package repository

import (
	"context"

	"github.com/Hidayathamir/karcisdotcom/internal/config"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryUser.go -pkg=mock . UserRepository

type UserRepository interface {
	Create(ctx context.Context, db *gorm.DB, user *entity.User) error
	Update(ctx context.Context, db *gorm.DB, user *entity.User) error
	FindByID(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error
	FindByUsername(ctx context.Context, db *gorm.DB, user *entity.User, username string) error
	FindByVerificationToken(ctx context.Context, db *gorm.DB, user *entity.User, token string) error
}

var _ UserRepository = &UserRepositoryImpl{}

type UserRepositoryImpl struct {
	Cfg *config.Config
}

func NewUserRepository(cfg *config.Config) *UserRepositoryImpl {
	return &UserRepositoryImpl{
		Cfg: cfg,
	}
}
