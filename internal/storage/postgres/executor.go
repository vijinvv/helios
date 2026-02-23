package postgres

import (
	"context"
	"database/sql"
)

type executor interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

type executorProvider struct {
	db *sql.DB
}

func (e *executorProvider) Executor(ctx context.Context) executor {
	if tx, ok := ctx.Value(ctxKeyTx).(*sql.Tx); ok {
		return tx
	}
	return e.db
}
