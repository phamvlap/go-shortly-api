package ports

import "context"

// TransactionManager coordinates atomic database transactions across repositories.
type TransactionManager interface {
	// WithinTransaction executes fn inside a database transaction.
	// If fn returns an error or panics, the transaction is rolled back; otherwise it is committed.
	// If ctx already carries an active transaction, implementations should reuse it (e.g. via a save point).
	WithinTransaction(ctx context.Context, fn func(txCtx context.Context) error) error
}
