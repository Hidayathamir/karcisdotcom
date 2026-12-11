package repository

import (
	"context"
	"errors"
	"net/http"

	"github.com/Hidayathamir/karcisdotcom/internal/config"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/pkg/constant/column"
	"github.com/Hidayathamir/karcisdotcom/pkg/errkit"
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

func (r *UserRepositoryImpl) Create(ctx context.Context, db *gorm.DB, user *entity.User) error {
	err := db.WithContext(ctx).Create(user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			err = errkit.SetCode(err, http.StatusConflict)
		}
		return errkit.AddFuncName(err, "repository.(*UserRepositoryImpl).Create")
	}
	return nil
}

func (r *UserRepositoryImpl) Update(ctx context.Context, db *gorm.DB, user *entity.User) error {
	err := db.WithContext(ctx).Save(user).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*UserRepositoryImpl).Update")
	}
	return nil
}

func (r *UserRepositoryImpl) FindByID(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
	err := db.WithContext(ctx).Where(column.ID.Eq(id)).Take(user).Error
	if err != nil {
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "repository.(*UserRepositoryImpl).FindByID")
	}
	return nil
}

func (r *UserRepositoryImpl) FindByUsername(ctx context.Context, db *gorm.DB, user *entity.User, username string) error {
	err := db.WithContext(ctx).Where(column.Username.Eq(username)).Take(user).Error
	if err != nil {
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "repository.(*UserRepositoryImpl).FindByUsername")
	}
	return nil
}

func (r *UserRepositoryImpl) FindByVerificationToken(ctx context.Context, db *gorm.DB, user *entity.User, token string) error {
	err := db.WithContext(ctx).Where(column.VerificationToken.Eq(token)).Take(user).Error
	if err != nil {
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "repository.(*UserRepositoryImpl).FindByVerificationToken")
	}
	return nil
}
