package gdbc

import (
	"database/sql"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"time"
)

type fieldInfo struct {
	Column string
	Index  []int
}

type typeInfo struct {
	fields []fieldInfo
}

func (t *typeInfo) matchIndexes(columns []string) ([][]int, error) {
	indexes := make([][]int, len(columns))

	for i, column := range columns {
		for _, field := range t.fields {
			if field.Column == column {
				indexes[i] = field.Index
				continue
			}
		}

		return nil, fmt.Errorf("sql: expected %d destination arguments in Scan, column %s not found", len(columns), column)
	}

	return indexes, nil
}

var lookupTypeInfoCache sync.Map // map[reflect.Type]*typeInfo

func lookupTypeInfo(t reflect.Type) *typeInfo {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	if v, ok := lookupTypeInfoCache.Load(t); ok {
		return v.(*typeInfo)
	}

	info := makeTypeInfo(t)

	v, _ := lookupTypeInfoCache.LoadOrStore(t, info)
	return v.(*typeInfo)
}

var scannerInterface = reflect.TypeFor[sql.Scanner]()
var timeType = reflect.TypeFor[time.Time]()

func makeTypeInfo(t reflect.Type) *typeInfo {
	if t.Kind() != reflect.Struct || t == timeType || reflect.PointerTo(t).Implements(scannerInterface) {
		return &typeInfo{}
	}

	fields := make([]fieldInfo, 0, t.NumField())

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

		fields = append(fields, fieldInfo{
			Column: column,
			Index:  f.Index,
		})
	}

	return &typeInfo{fields: fields}
}
