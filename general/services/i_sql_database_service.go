package services

import (
	"context"
)

type ISQLDatabaseService interface {
	Exec(query string, args []any) error
	Execs(query string, argss [][]any) error
	Row(query string, args []any) (map[string]any, error)
	Rows(query string, args []any) ([]map[string]any, error)
	ExecContext(ctx context.Context, query string, args []any) error
	ExecsContext(ctx context.Context, query string, argss [][]any) error
	RowContext(ctx context.Context, query string, args []any) (map[string]any, error)
	RowsContext(ctx context.Context, query string, args []any) ([]map[string]any, error)
}
