package cache

import (
	"context"

	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/pkg/logkit"
	"github.com/Hidayathamir/karcisdotcom/pkg/retrykit"
	"github.com/Hidayathamir/karcisdotcom/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ UserCache = &UserCacheMwLogger{}

type UserCacheMwLogger struct {
	Next UserCache
}

func NewUserCacheMwLogger(next UserCache) *UserCacheMwLogger {
	return &UserCacheMwLogger{
		Next: next,
	}
}

func (u *UserCacheMwLogger) Get(ctx context.Context, id int64) (*dto.UserAuth, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	userAuth, err := retrykit.CacheRetryWithData(ctx, func() (*dto.UserAuth, error) {
		return u.Next.Get(ctx, id)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"id":        id,
		"user_auth": userAuth,
	}
	logkit.LogMw(ctx, fields, err)

	return userAuth, err
}

func (u *UserCacheMwLogger) Set(ctx context.Context, userAuth *dto.UserAuth) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.CacheRetry(ctx, func() error {
		return u.Next.Set(ctx, userAuth)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"user_auth": userAuth,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (u *UserCacheMwLogger) Delete(ctx context.Context, id int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.CacheRetry(ctx, func() error {
		return u.Next.Delete(ctx, id)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"id": id,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}
