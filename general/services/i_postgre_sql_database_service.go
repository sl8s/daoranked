package services

import (
	"context"
)

type IPostgreSQLDatabaseService interface {
	Exec(source string, query string, args []any) error
	Execs(source string, query string, argss [][]any) error
	Row(source string, query string, args []any) (map[string]any, error)
	Rows(source string, query string, args []any) ([]map[string]any, error)
	ExecContext(source string, ctx context.Context, query string, args []any) error
	ExecsContext(source string, ctx context.Context, query string, argss [][]any) error
	RowContext(source string, ctx context.Context, query string, args []any) (map[string]any, error)
	RowsContext(source string, ctx context.Context, query string, args []any) ([]map[string]any, error)
}
