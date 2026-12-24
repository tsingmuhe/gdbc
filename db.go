package gdbc

import (
	"context"
	"database/sql"
	"errors"
)

type DB struct {
	sqlDB *sql.DB
}

func New(sqlDB *sql.DB) *DB {
	db := new(DB)
	db.sqlDB = sqlDB
	return db
}

func (db *DB) Ping(ctx context.Context) error {
	return db.sqlDB.PingContext(ctx)
}

func (db *DB) Stats() sql.DBStats {
	return db.sqlDB.Stats()
}

func (db *DB) Prepare(ctx context.Context, query string) (*sql.Stmt, error) {
	return db.sqlDB.PrepareContext(ctx, query)
}

func (db *DB) Exec(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return db.sqlDB.ExecContext(ctx, query, args...)
}

func (db *DB) Query[T any](ctx context.Context, query string, args ...any) ([]T, error) {
	return nil, nil
}

func (db *DB) QueryRow[T any](ctx context.Context, query string, args ...any) (T, error) {
	var value T

	r := db.queryRow(ctx, query, args...)
	if err := r.Err(); err != nil {
		return value, err
	}

	if err := scanRow(r, &value); err != nil {
		var zero T
		return zero, err
	}

	return value, nil
}

func (db *DB) queryRow(ctx context.Context, query string, args ...any) *Row {
	rows, err := db.sqlDB.QueryContext(ctx, query, args...)
	return &Row{rows: rows, err: err}
}

func (db *DB) Begin(ctx context.Context) (*sql.Tx, error) {
	return db.sqlDB.BeginTx(ctx, nil)
}

func (db *DB) Close() error {
	return db.sqlDB.Close()
}

type Row struct {
	err  error
	rows *sql.Rows
}

func (r *Row) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}

	defer r.rows.Close()
	if scanArgsContainRawBytes(dest) {
		return errors.New("sql: RawBytes isn't allowed on Row.Scan")
	}

	if !r.rows.Next() {
		if err := r.rows.Err(); err != nil {
			return err
		}
		return sql.ErrNoRows
	}

	err := r.rows.Scan(dest...)
	if err != nil {
		return err
	}

	return r.rows.Close()
}

func (r *Row) Err() error {
	return r.err
}

func (r *Row) Columns() ([]string, error) {
	if r.err != nil {
		return nil, r.err
	}
	return r.rows.Columns()
}

func (r *Row) ColumnTypes() ([]*sql.ColumnType, error) {
	if r.err != nil {
		return nil, r.err
	}
	return r.rows.ColumnTypes()
}

func scanArgsContainRawBytes(args []any) bool {
	for _, a := range args {
		if _, ok := a.(*sql.RawBytes); ok {
			return true
		}
	}
	return false
}
