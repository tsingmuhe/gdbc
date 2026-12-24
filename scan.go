package gdbc

import (
	"database/sql"
	"errors"
	"reflect"
	"strings"
	"sync"
	"time"
)

func scanRow(r *Row, dest any) error {
	dpv := reflect.ValueOf(dest)
	if dpv.Kind() != reflect.Pointer {
		return errors.New("destination not a pointer")
	}
	if dpv.IsNil() {
		return errors.New("destination pointer is nil")
	}

	dv := reflect.Indirect(dpv)
	if dv.Kind() == reflect.Pointer {
		dv.Set(reflect.New(dv.Type().Elem()))
		return scanRow(r, dv.Interface())
	}

	info := lookupScanInfo(dv.Type())
	if len(info.fields) == 0 {
		return r.Scan(dest)
	}

	columns, err := r.Columns()
	if err != nil {
		return err
	}

	dests := make([]any, len(columns))
	for i, column := range columns {
		index := info.lookupIndex(column)
		if index == nil {
			dests[i] = new(any)
			continue
		}

		dests[i] = dv.FieldByIndex(index).Addr().Interface()
	}

	return r.Scan(dests...)
}

type dbField struct {
	Name   string
	Column string
	Type   reflect.Type
	Tag    reflect.StructTag
	Index  []int
}

type scanInfo struct {
	fields []dbField
}

func (s *scanInfo) lookupIndex(column string) []int {
	for _, field := range s.fields {
		if field.Column == column {
			return field.Index
		}
	}

	return nil
}

var lookupScanInfoCache sync.Map // map[reflect.Type]*scanInfo

func lookupScanInfo(t reflect.Type) *scanInfo {
	if v, ok := lookupScanInfoCache.Load(t); ok {
		return v.(*scanInfo)
	}

	info := makeScanInfo(t)

	v, _ := lookupScanInfoCache.LoadOrStore(t, info)
	return v.(*scanInfo)
}

var scannerInterface = reflect.TypeFor[sql.Scanner]()
var timeType = reflect.TypeFor[time.Time]()

func makeScanInfo(t reflect.Type) *scanInfo {
	if t.Kind() != reflect.Struct || t == timeType || reflect.PointerTo(t).Implements(scannerInterface) {
		return &scanInfo{}
	}

	fields := make([]dbField, 0, t.NumField())

	for f := range t.Fields() {
		if !f.IsExported() || f.Anonymous {
			continue
		}

		tag, _, _ := strings.Cut(f.Tag.Get("db"), ",")
		if tag == "-" {
			continue
		}

		column := tag
		if column == "" {
			column = strings.ToLower(f.Name)
		}

		fields = append(fields, dbField{
			Name:   f.Name,
			Column: column,
			Type:   f.Type,
			Tag:    f.Tag,
			Index:  f.Index,
		})
	}

	return &scanInfo{fields: fields}
}
