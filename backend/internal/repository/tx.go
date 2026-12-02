// Package repository - доступ к базе через GORM. Запросы параметризованы:
// значения уходят отдельно от текста SQL, склейки строк с данными здесь нет.
package repository

import (
	"context"

	"gorm.io/gorm"
)

type txKey struct{}

// TxManager открывает транзакцию и кладёт её в контекст. Репозитории берут
// соединение через conn(ctx), поэтому сервису не нужно знать про *gorm.DB,
// а все вызовы внутри WithinTx идут одной транзакцией.
type TxManager struct {
	db *gorm.DB
}

func NewTxManager(db *gorm.DB) *TxManager {
	return &TxManager{db: db}
}

func (m *TxManager) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := ctx.Value(txKey{}).(*gorm.DB); ok {
		return fn(ctx)
	}
	return m.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(context.WithValue(ctx, txKey{}, tx))
	})
}

func conn(ctx context.Context, db *gorm.DB) *gorm.DB {
	if tx, ok := ctx.Value(txKey{}).(*gorm.DB); ok {
		return tx.WithContext(ctx)
	}
	return db.WithContext(ctx)
}
