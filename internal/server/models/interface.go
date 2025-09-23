package models

import (
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"strings"
)

func Scan(db *sql.DB, dest Model, where string, args ...any) error {
	rv := reflect.ValueOf(dest)
	if rv.Kind() != reflect.Ptr || rv.IsNil() {
		return errors.New("dest must be a non-nil pointer to struct")
	}
	rv = rv.Elem()
	if rv.Kind() != reflect.Struct {
		return errors.New("dest must point to a struct")
	}

	table := dest.Table()

	var cols []string
	var ptrs []any
	rt := rv.Type()
	for i := 0; i < rt.NumField(); i++ {
		tag := rt.Field(i).Tag.Get("db")
		if tag == "" {
			continue
		}
		cols = append(cols, tag)
		ptrs = append(ptrs, rv.Field(i).Addr().Interface())
	}

	query := "SELECT " + strings.Join(cols, ", ") + " FROM " + table
	if where != "" {
		query += " WHERE " + where
	}

	fmt.Println(query)

	row := db.QueryRow(query, args...)
	return row.Scan(ptrs...)
}

// func Save(db *sql.DB, src Model, args ...any) error {
// 	rv := reflect.ValueOf(src)
// 	if rv.Kind() != reflect.Ptr || rv.IsNil() {
// 		return errors.New("dest must be a non-nil pointer to struct")
// 	}
// 	rv = rv.Elem()
// 	if rv.Kind() != reflect.Struct {
// 		return errors.New("dest must point to a struct")
// 	}

// 	table := src.Table()
// 	var cols []string
// 	var ptrs []any

// 	rt := rv.Type()
// 	for i := 0; i < rt.NumField(); i++ {
// 		tag := rt.Field(i).Tag.Get("db")
// 		if tag == "" {
// 			continue
// 		}
// 		cols = append(cols, tag)
// 		ptrs = append(ptrs, rv.Field(i).Addr().Interface())
// 	}

// 	query := strings.Builder{}
// 	return nil
// }
