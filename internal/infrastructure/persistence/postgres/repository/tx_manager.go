package repository

import (
	"context"

	"gorm.io/gorm"
)

type txKey struct{}

type GormTx struct {
	db *gorm.DB
}

func NewGormTx(db *gorm.DB) *GormTx {
	return &GormTx{db: db}
}

func (m *GormTx) Do(ctx context.Context, fn func(ctx context.Context) error) error {
	return m.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(context.WithValue(ctx, txKey{}, tx))
	})
}

func dbFrom(ctx context.Context, fallback *gorm.DB) *gorm.DB {
	if tx, ok := ctx.Value(txKey{}).(*gorm.DB); ok {
		return tx.WithContext(ctx)
	}
	return fallback.WithContext(ctx)
}
