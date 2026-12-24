package gdbc

import (
	"errors"
	"reflect"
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

	fi := lookupFieldInfo(dv.Type())
	if len(fi.fields) == 0 {
		return r.Scan(dest)
	}

	columns, err := r.Columns()
	if err != nil {
		return err
	}

	indexes, err := fi.matchIndexes(columns)
	if err != nil {
		return err
	}

	av := addressableValue(dv)
	dests := make([]any, len(columns))
	for i, index := range indexes {
		dests[i] = av.FieldByIndex(index).Addr().Interface()
	}

	return r.Scan(dests...)
}

func addressableValue(v reflect.Value) reflect.Value {
	for v.Kind() == reflect.Pointer {
		v.Set(reflect.New(v.Type().Elem()))
		v = v.Elem()
	}

	return v
}
