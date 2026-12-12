package cache

import (
	"context"

	"github.com/Hidayathamir/karcisdotcom/internal/dto"
)

//go:generate moq -out=../../mock/MockCacheUser.go -pkg=mock . UserCache

type UserCache interface {
	Get(ctx context.Context, id int64) (*dto.UserAuth, error)
	Set(ctx context.Context, userAuth *dto.UserAuth) error
	Delete(ctx context.Context, id int64) error
}
