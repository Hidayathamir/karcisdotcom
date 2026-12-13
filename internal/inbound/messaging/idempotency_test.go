package messaging_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Hidayathamir/karcisdotcom/internal/inbound/messaging"
	"github.com/Hidayathamir/karcisdotcom/internal/mock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/twmb/franz-go/pkg/kgo"
)

func fakeUsecase(t *testing.T) *mock.IdempotencyUsecaseMock {
	t.Helper()
	return &mock.IdempotencyUsecaseMock{}
}

func recordWithKey(key string) *kgo.Record {
	return &kgo.Record{
		Key:    []byte("k"),
		Value:  []byte("v"),
		Topic:  "user.followed",
		Offset: 5,
		Headers: []kgo.RecordHeader{
			{Key: "x-idempotency-key", Value: []byte(key)},
		},
	}
}

func TestIdempotencyHandlerSinglePostInsert_HandlerError_NoInsert_RedeliveryExecutes(t *testing.T) {
	usecase := fakeUsecase(t)
	inserts := 0
	usecase.InsertIfNotExistsFunc = func(_ context.Context, _ string, _ string, _ string, _ int32, _ int64) (bool, error) {
		inserts++
		return true, nil
	}
	failNext := true
	runs := 0
	handler := messaging.IdempotencyHandlerSinglePostInsert(usecase, "group-a", func(_ context.Context, _ *kgo.Record) error {
		runs++
		if failNext {
			failNext = false
			return errors.New("smtp boom")
		}
		return nil
	})
	record := recordWithKey("key-1")
	require.Error(t, handler(context.Background(), record))
	assert.Equal(t, 0, inserts, "handler error writes no de-dup row")
	require.NoError(t, handler(context.Background(), record))
	assert.Equal(t, 2, runs, "redelivery after handler failure must re-run handler")
	assert.Equal(t, 1, inserts)
}

func TestIdempotencyHandlerSinglePostInsert_HandlerPanic_NoInsert(t *testing.T) {
	usecase := fakeUsecase(t)
	inserts := 0
	usecase.InsertIfNotExistsFunc = func(_ context.Context, _ string, _ string, _ string, _ int32, _ int64) (bool, error) {
		inserts++
		return true, nil
	}
	handler := messaging.IdempotencyHandlerSinglePostInsert(usecase, "group-a", func(_ context.Context, _ *kgo.Record) error {
		panic("crash before send")
	})
	assert.Panics(t, func() { _ = handler(context.Background(), recordWithKey("key-2")) })
	assert.Equal(t, 0, inserts, "panic before insert writes no row; redelivery re-runs")
}

func TestIdempotencyHandlerSinglePostInsert_Success_InsertsOnce(t *testing.T) {
	usecase := fakeUsecase(t)
	inserts := 0
	usecase.InsertIfNotExistsFunc = func(_ context.Context, _ string, _ string, _ string, _ int32, _ int64) (bool, error) {
		inserts++
		return true, nil
	}
	handler := messaging.IdempotencyHandlerSinglePostInsert(usecase, "group-a", func(_ context.Context, _ *kgo.Record) error { return nil })
	require.NoError(t, handler(context.Background(), recordWithKey("key-3")))
	assert.Equal(t, 1, inserts)
}

func TestIdempotencyHandlerSinglePostInsert_DuplicateAfterSuccess_RerunsHandler(t *testing.T) {
	usecase := fakeUsecase(t)
	rows := map[string]bool{}
	usecase.InsertIfNotExistsFunc = func(_ context.Context, key string, _ string, _ string, _ int32, _ int64) (bool, error) {
		if rows[key] {
			return false, nil
		}
		rows[key] = true
		return true, nil
	}
	runs := 0
	handler := messaging.IdempotencyHandlerSinglePostInsert(usecase, "group-a", func(_ context.Context, _ *kgo.Record) error {
		runs++
		return nil
	})
	record := recordWithKey("key-4")
	require.NoError(t, handler(context.Background(), record))
	require.NoError(t, handler(context.Background(), record))
	assert.Equal(t, 2, runs, "post-insert always runs handler first; duplicate re-sends (stable Message-ID dedupes at provider)")
}

func TestIdempotencyHandlerSinglePostInsert_InsertFailsAfterSend_FailOpenNil(t *testing.T) {
	usecase := fakeUsecase(t)
	usecase.InsertIfNotExistsFunc = func(_ context.Context, _ string, _ string, _ string, _ int32, _ int64) (bool, error) {
		return false, errors.New("db boom")
	}
	handler := messaging.IdempotencyHandlerSinglePostInsert(usecase, "group-a", func(_ context.Context, _ *kgo.Record) error { return nil })
	require.NoError(t, handler(context.Background(), recordWithKey("key-5")))
}

func TestIdempotencyHandlerSinglePostInsert_MissingKey_BareHandler(t *testing.T) {
	usecase := fakeUsecase(t)
	usecase.InsertIfNotExistsFunc = func(_ context.Context, _ string, _ string, _ string, _ int32, _ int64) (bool, error) {
		require.Fail(t, "missing key must not insert")
		return true, nil
	}
	runs := 0
	handler := messaging.IdempotencyHandlerSinglePostInsert(usecase, "group-a", func(_ context.Context, _ *kgo.Record) error {
		runs++
		return nil
	})
	record := &kgo.Record{Topic: "email.verification", Offset: 5}
	require.NoError(t, handler(context.Background(), record))
	assert.Equal(t, 1, runs)
}
