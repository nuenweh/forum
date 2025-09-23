package models

import (
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
)

func Scan(db *sql.DB, dest Model, where string, args ...any) error {
	SQLTable, cols, ptrs, err := getFields(dest, false)
	if err != nil {
		return err
	}

	query := "SELECT " + strings.Join(cols, ", ") + " FROM " + SQLTable
	if where != "" {
		query += " WHERE " + where
	}

	row := db.QueryRow(query, args...)
	return row.Scan(ptrs...)
}

func ScanAll(db *sql.DB, dest []Model, query string, args ...any) error {
	return nil
}

func Save(db *sql.DB, src Model) error {
	table, cols, ptrs, err := getFields(src, true)
	if err != nil {
		return err
	}
	placeholders := slices.Repeat([]string{"?"}, len(cols))
	query := fmt.Sprintf(
		"INSERT INTO %s (%s) VALUES (%s)",
		table,
		strings.Join(cols, ", "),
		strings.Join(placeholders, ", "),
	)

	_, err = db.Exec(query, ptrs...)
	return err
}

func Remove(db *sql.DB, src Model, where string) error {
	table := src.Table()
	query := fmt.Sprintln("DELETE FROM", table, "WHERE", where)
	_, err := db.Exec(query)
	return err
}

func Update(db *sql.DB, src Model, where string) error {
	table, cols, ptrs, err := getFields(src, true)
	if err != nil {
		return err
	}
	if len(cols) == 0 {
		return errors.New("no updateable columns found")
	}

	pairs := make([]string, len(cols))
	for i, col := range cols {
		pairs[i] = col + " = ?"
	}

	query := fmt.Sprintf(
		"UPDATE %s SET %s WHERE %s",
		table,
		strings.Join(pairs, ", "),
		where,
	)
	_, err = db.Exec(query, ptrs...)
	return err
}

func getFields(src Model, guard bool) (table string, cols []string, ptrs []any, err error) {
	rv := reflect.ValueOf(src)
	if rv.Kind() != reflect.Ptr || rv.IsNil() {
		err = errors.New("src must be a non-nil pointer to struct")
		return
	}
	rv = rv.Elem()
	if rv.Kind() != reflect.Struct {
		err = errors.New("src must point to a struct")
		return
	}

	table = src.Table()

	rt := rv.Type()
	for i := 0; i < rt.NumField(); i++ {
		dbTag := rt.Field(i).Tag.Get("db")
		skip := rt.Field(i).Tag.Get("dbguarded") == "true"
		if dbTag == "" || skip && guard {
			continue
		}
		cols = append(cols, dbTag)
		ptrs = append(ptrs, rv.Field(i).Addr().Interface())
	}

	if len(cols) == 0 {
		err = errors.New("no insertable columns found")
	}
	return
}
