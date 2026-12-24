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
	err  error
	rows *sql.Rows
}

func (r *Row) Scan(dest any) error {
	if r.err != nil {
		return r.err
	}

	defer r.rows.Close()

	v := reflect.ValueOf(dest)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return errors.New("destination not a non-nil pointer reference")
	}

	vt := v.Type()
	dt := indirectType(vt)

	if isRawBytesType(dt) {
		return errors.New("sql: RawBytes isn't allowed on Scan")
	}

	if isScannable(dt) {
		if !r.rows.Next() {
			if err := r.rows.Err(); err != nil {
				return err
			}
			return sql.ErrNoRows
		}

		if err := r.rows.Scan(dest); err != nil {
			return err
		}

		return r.rows.Close()
	}

	columns, err := r.rows.Columns()
	if err != nil {
		return err
	}

	dests, err := makeDests(columns, structFields(dt), v)
	if err != nil {
		return err
	}

	if !r.rows.Next() {
		if err := r.rows.Err(); err != nil {
			return err
		}
		return sql.ErrNoRows
	}

	err = r.rows.Scan(dests...)
	if err != nil {
		return err
	}

	return r.rows.Close()
}

func makeDests(columns []string, fields map[string][]int, value reflect.Value) ([]any, error) {
	dests := make([]any, len(columns))

	v := value
	for v.Kind() == reflect.Pointer {
		if v.IsNil() {
			v.Set(reflect.New(v.Type().Elem()))
		}
		v = v.Elem()
	}

	for i, column := range columns {
		index := fields[column]
		if index == nil {
			dests[i] = new(any)
			continue
		}

		f := fieldByIndex(v, index)

		ft := f.Type()
		dft := indirectType(ft)
		if isRawBytesType(dft) {
			return nil, errors.New("sql: RawBytes isn't allowed on Scan")
		}

		dests[i] = f.Addr().Interface()
	}

	return dests, nil
}
