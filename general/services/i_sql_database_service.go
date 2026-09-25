package services

import (
	"context"
)

type ISQLDatabaseService interface {
	Exec(query string, m map[string]any) error
	Execs(query string, ms []map[string]any) error
	Row(query string, m map[string]any) (map[string]any, error)
	Rows(query string, m map[string]any) ([]map[string]any, error)
	ExecContext(ctx context.Context, query string, m map[string]any) error
	ExecsContext(ctx context.Context, query string, ms []map[string]any) error
	RowContext(ctx context.Context, query string, m map[string]any) (map[string]any, error)
	RowsContext(ctx context.Context, query string, m map[string]any) ([]map[string]any, error)
}
