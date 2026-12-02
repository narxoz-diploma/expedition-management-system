package service

import (
	"context"
	"io"
	"testing"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/apperr"
)

// fakeTx выполняет функцию сразу: транзакции в юнит-тестах проверять
// нечем, это работа интеграционных тестов на настоящей базе.
type fakeTx struct{}

func (fakeTx) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

func silentLog() logrus.FieldLogger {
	log := logrus.New()
	log.SetOutput(io.Discard)
	return log
}

func fixedClock(t time.Time) Clock {
	return func() time.Time { return t }
}

// requireCode проверяет код ошибки, а не только её наличие: тест, который
// проходит на любой ошибке, пропустит и чужую.
func requireCode(t *testing.T, err error, code string) {
	t.Helper()
	require.Error(t, err)
	appErr, ok := apperr.As(err)
	require.True(t, ok, "ожидалась apperr.Error, пришла %T: %v", err, err)
	require.Equal(t, code, appErr.Code)
}
