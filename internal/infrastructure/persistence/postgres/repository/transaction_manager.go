package repository

import (
	"context"

	"github.com/phamvlap/shortly-api/internal/application/ports"
	"gorm.io/gorm"
)

// txContextKey is an unexported key used to store an active *gorm.DB transaction in context.Context.
type txContextKey struct{}

// GormTransactionManager implements ports.TransactionManager using GORM.
type GormTransactionManager struct {
	db *gorm.DB
}

var _ ports.TransactionManager = (*GormTransactionManager)(nil)

// NewGormTransactionManager creates a GormTransactionManager backed by the given GORM DB pool.
func NewGormTransactionManager(db *gorm.DB) *GormTransactionManager {
	return &GormTransactionManager{db: db}
}

// WithinTransaction runs fn inside a database transaction and passes a child context
// carrying that transaction. Repositories reading from txCtx via dbFromContext will
// participate in the same transaction automatically.
//
// If ctx already contains an active transaction, GORM runs fn inside a savepoint
// instead of opening a separate connection.
func (m *GormTransactionManager) WithinTransaction(ctx context.Context, fn func(txCtx context.Context) error) error {
	return dbFromContext(ctx, m.db).Transaction(func(tx *gorm.DB) error {
		txCtx := context.WithValue(ctx, txContextKey{}, tx)
		return fn(txCtx)
	})
}

// dbFromContext returns the active transaction *gorm.DB stored in ctx if present,
// or falls back to the provided *gorm.DB pool, bound to ctx.
func dbFromContext(ctx context.Context, fallback *gorm.DB) *gorm.DB {
	if db, ok := ctx.Value(txContextKey{}).(*gorm.DB); ok && db != nil {
		return db.WithContext(ctx)
	}
	return fallback.WithContext(ctx)
}
