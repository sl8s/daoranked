package services

import (
	"context"
	"database/sql"
	"errors"
	"general/services"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	"github.com/sl8s/smv/packages/smvgo/v2"
	"strconv"
	"time"
)

type postgreSQLDatabaseService struct {
	db *sqlx.DB
}

var instancePostgreSQLDatabaseService *postgreSQLDatabaseService

func (pSQLDS *postgreSQLDatabaseService) Exec(source string, query string, args []any) error {
	_, err := pSQLDS.db.Exec(query, args...)
	return err
}

func (pSQLDS *postgreSQLDatabaseService) Execs(source string, query string, argss [][]any) error {
	tx, errorBegin := pSQLDS.db.Begin()
	if errorBegin != nil {
		return errorBegin
	}
	defer tx.Rollback()
	for _, args := range argss {
		_, errorTx := tx.Exec(query, args...)
		if errorTx != nil {
			return errorTx
		}
	}
	errorCommit := tx.Commit()
	if errorCommit != nil {
		return errorCommit
	}
	return nil
}

func (pSQLDS *postgreSQLDatabaseService) Row(source string, query string, args []any) (map[string]interface{}, error) {
	m := make(map[string]interface{})
	errorMS := pSQLDS.db.QueryRowx(query, args...).MapScan(m)
	if errorMS != nil && !(errors.Is(errorMS, sql.ErrNoRows)) {
		return nil, errorMS
	}
	return m, nil
}

func (pSQLDS *postgreSQLDatabaseService) Rows(source string, query string, args []any) ([]map[string]interface{}, error) {
	rows, errorQ := pSQLDS.db.Queryx(query, args...)
	if errorQ != nil {
		return nil, errorQ
	}
	defer rows.Close()
	ms := make([]map[string]interface{}, 0)
	for rows.Next() {
		m := make(map[string]interface{})
		errorMS := rows.MapScan(m)
		if errorMS != nil && !(errors.Is(errorMS, sql.ErrNoRows)) {
			return nil, errorMS
		}
		ms = append(ms, m)
	}
	errorR := rows.Err()
	if errorR != nil {
		return nil, errorR
	}
	return ms, nil
}

func (pSQLDS *postgreSQLDatabaseService) ExecContext(source string, ctx context.Context, query string, args []any) error {
	if ctx == nil {
		return smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			"ctx == nil. In the func ExecContext",
		)
	}
	_, err := pSQLDS.db.ExecContext(ctx, query, args...)
	return err
}

func (pSQLDS *postgreSQLDatabaseService) ExecsContext(source string, ctx context.Context, query string, argss [][]any) error {
	if ctx == nil {
		return smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			"ctx == nil. In the func ExecsContext",
		)
	}
	tx, errorBegin := pSQLDS.db.BeginTx(ctx, nil)
	if errorBegin != nil {
		return errorBegin
	}
	defer tx.Rollback()
	for _, args := range argss {
		_, errorTx := tx.ExecContext(ctx, query, args...)
		if errorTx != nil {
			return errorTx
		}
	}
	errorCommit := tx.Commit()
	if errorCommit != nil {
		return errorCommit
	}
	return nil
}

func (pSQLDS *postgreSQLDatabaseService) RowContext(source string, ctx context.Context, query string, args []any) (map[string]interface{}, error) {
	if ctx == nil {
		return nil, smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			"ctx == nil. In the func RowContext",
		)
	}
	m := make(map[string]interface{})
	errorMS := pSQLDS.db.QueryRowxContext(ctx, query, args...).MapScan(m)
	if errorMS != nil && !(errors.Is(errorMS, sql.ErrNoRows)) {
		return nil, errorMS
	}
	return m, nil
}

func (pSQLDS *postgreSQLDatabaseService) RowsContext(source string, ctx context.Context, query string, args []any) ([]map[string]interface{}, error) {
	if ctx == nil {
		return nil, smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			"ctx == nil. In the func RowsContext",
		)
	}
	rows, errorQ := pSQLDS.db.QueryxContext(ctx, query, args...)
	if errorQ != nil {
		return nil, errorQ
	}
	defer rows.Close()
	ms := make([]map[string]interface{}, 0)
	for rows.Next() {
		m := make(map[string]interface{})
		errorMS := rows.MapScan(m)
		if errorMS != nil && !(errors.Is(errorMS, sql.ErrNoRows)) {
			return nil, errorMS
		}
		ms = append(ms, m)
	}
	errorR := rows.Err()
	if errorR != nil {
		return nil, errorR
	}
	return ms, nil
}

func InitToPostgreSQLDatabaseServiceFromUrlAndStrPool(url string, strPool string) error {
	if instancePostgreSQLDatabaseService != nil {
		return smvgo.NewLocalError(
			"InitToPostgreSQLDatabaseServiceFromUrlAndPool",
			smvgo.DeveloperByEnumGuilty(),
			"instancePostgreSQLDatabaseService != nul. Please not call func InitToPostgreSQLDatabaseServiceFromUrlAndStrPool",
		)
	}
	pool, errorAtoi := strconv.Atoi(strPool)
	if errorAtoi != nil {
		return smvgo.NewLocalError(
			"InitToPostgreSQLDatabaseServiceFromUrlAndPool",
			smvgo.DeveloperByEnumGuilty(),
			"pool is not a number",
		)
	}
	db := sqlx.MustOpen("pgx", url)
	db.SetMaxOpenConns(pool)
	db.SetMaxIdleConns(pool)
	db.SetConnMaxLifetime(15 * time.Minute)
	instancePostgreSQLDatabaseService = &postgreSQLDatabaseService{
		db: db,
	}
	return nil
}

func DisposeToPostgreSQLDatabaseService() error {
	if instancePostgreSQLDatabaseService == nil {
		return smvgo.NewLocalError(
			"DisposeToPostgreSQLDatabaseService",
			smvgo.DeveloperByEnumGuilty(),
			"instancePostgreSQLDatabaseService == nil. Please call func InitToPostgreSQLDatabaseServiceFromUrlAndStrPool before call func DisposeToPostgreSQLDatabaseService",
		)
	}
	return instancePostgreSQLDatabaseService.db.Close()
}

func InstancePostgreSQLDatabaseService() (services.IPostgreSQLDatabaseService, error) {
	if instancePostgreSQLDatabaseService == nil {
		return nil, smvgo.NewLocalError(
			"InstancePostgreSQLDatabaseService",
			smvgo.DeveloperByEnumGuilty(),
			"instancePostgreSQLDatabaseService == nil. Please call func InitToPostgreSQLDatabaseServiceFromUrlAndStrPool before call func InstancePostgreSQLDatabaseService",
		)
	}
	return instancePostgreSQLDatabaseService, nil
}
