package gdbc

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
)

type DB struct {
	sqlDB *sql.DB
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
	//todo
}

func (db *DB) QueryRow[T any](ctx context.Context, query string, args ...any) (T, error) {
	var value T

	rows, err := db.sqlDB.QueryContext(ctx, query, args...)
	if err != nil {
		return value, err
	}

	row := &Row{rows: rows}
	err = row.Scan(&value)
	if err != nil {
		var zero T
		return zero, err
	}

	return value, nil
}

func (db *DB) Begin(ctx context.Context) (*sql.Tx, error) {
	return db.sqlDB.BeginTx(ctx, nil)
}

func (db *DB) Close() error {
	return db.sqlDB.Close()
}

type Row struct {
	// One of these two will be non-nil:
	err  error
	rows *sql.Rows
}

func (r *Row) Scan(dest any) error {
	if r.err != nil {
		return r.err
	}

	defer r.rows.Close()

	if _, ok := dest.(*sql.RawBytes); ok {
		return errors.New("sql: RawBytes isn't allowed on Row.Scan")
	}

	columns, err := r.rows.Columns()
	if err != nil {
		return err
	}

	if !r.rows.Next() {
		if err := r.rows.Err(); err != nil {
			return err
		}
		return sql.ErrNoRows
	}

	fields, ok := columnFields(reflect.TypeOf(dest))
	if !ok {
		if err := r.rows.Scan(dest); err != nil {
			return err
		}

		return r.rows.Close()
	}

	byFields := map[string][]int{}
	for _, f := range fields {
		byFields[f.Name] = f.Index
	}

	byColumns := make([][]int, len(columns))
	for i, column := range columns {
		byColumns[i] = byFields[column]
	}

	value := reflect.ValueOf(dest)
	for value.Kind() == reflect.Pointer {
		if value.IsNil() {
			value.Set(reflect.New(value.Type().Elem()))
		}
		value = value.Elem()
	}

	dests := make([]any, len(columns))
	for i, index := range byColumns {
		if index == nil {
			dests[i] = new(any)
			continue
		}
		dests[i] = pointer(field(value, index))
	}

	if err := r.rows.Scan(dests...); err != nil {
		return err
	}

	return r.rows.Close()
}

func New() *DB {
	db := new(DB)
	return db
}
