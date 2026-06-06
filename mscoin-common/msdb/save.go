package msdb

import (
	"context"
	"fmt"
	"github.com/jmoiron/sqlx"
	"reflect"
	"strings"
)

func Save(ctx context.Context, conn DbConn, table string, data any) error {
	columns, values, hasID, idValue, err := collectColumns(data)
	if err != nil {
		return err
	}
	if !hasID || isZeroValue(idValue) {
		return insert(ctx, conn, table, columns, values)
	}
	return updateByID(ctx, conn, table, columns, values, idValue)
}

func insert(ctx context.Context, conn DbConn, table string, columns []string, values []any) error {
	holders := make([]string, len(columns))
	for i := range holders {
		holders[i] = "?"
	}
	query := fmt.Sprintf(
		"INSERT INTO %s (%s) VALUES (%s)",
		table,
		strings.Join(columns, ","),
		strings.Join(holders, ","),
	)
	_, err := sqlx.NamedExecContext(ctx, conn, query, buildNamedMap(columns, values))
	if err == nil {
		return nil
	}
	_, err = conn.ExecContext(ctx, query, values...)
	return err
}

func updateByID(ctx context.Context, conn DbConn, table string, columns []string, values []any, idValue any) error {
	setClauses := make([]string, 0, len(columns))
	args := make([]any, 0, len(columns)+1)
	for i, column := range columns {
		if column == "id" {
			continue
		}
		setClauses = append(setClauses, column+"=?")
		args = append(args, values[i])
	}
	args = append(args, idValue)
	query := fmt.Sprintf("UPDATE %s SET %s WHERE id=?", table, strings.Join(setClauses, ","))
	_, err := conn.ExecContext(ctx, query, args...)
	return err
}

func collectColumns(data any) ([]string, []any, bool, any, error) {
	value := reflect.ValueOf(data)
	if value.Kind() == reflect.Pointer {
		if value.IsNil() {
			return nil, nil, false, nil, UnsupportedSaveValue("")
		}
		value = value.Elem()
	}
	if value.Kind() != reflect.Struct {
		return nil, nil, false, nil, UnsupportedSaveValue("")
	}
	typ := value.Type()
	columns := make([]string, 0, value.NumField())
	values := make([]any, 0, value.NumField())
	var (
		hasID   bool
		idValue any
	)
	for i := 0; i < value.NumField(); i++ {
		field := typ.Field(i)
		if !field.IsExported() {
			continue
		}
		column := parseGormColumn(field.Tag.Get("gorm"))
		if column == "" {
			column = toSnake(field.Name)
		}
		fieldValue := value.Field(i)
		if column == "id" {
			hasID = true
			idValue = fieldValue.Interface()
			if isZeroValue(idValue) {
				continue
			}
		}
		columns = append(columns, column)
		values = append(values, fieldValue.Interface())
	}
	return columns, values, hasID, idValue, nil
}

func isZeroValue(value any) bool {
	if value == nil {
		return true
	}
	return reflect.ValueOf(value).IsZero()
}

func buildNamedMap(columns []string, values []any) map[string]any {
	m := make(map[string]any, len(columns))
	for i, column := range columns {
		m[column] = values[i]
	}
	return m
}
