package models

import (
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
)

type DB struct {
	*sql.DB
}

func (db *DB) Fetch(dest Model, where string, args ...any) error {
	table := dest.Table()
	cols, ptrs, err := getFields(dest, false)
	if err != nil {
		return err
	}

	query := "SELECT " + strings.Join(cols, ", ") + " FROM " + table
	if where != "" {
		query += " WHERE " + where
	}

	row := db.QueryRow(query, args...)
	return row.Scan(ptrs...)
}

func (db *DB) Create(src Model) (id uint, err error) {
	table := src.Table()
	cols, ptrs, err := getFields(src, true)
	if err != nil {
		return
	}
	placeholders := slices.Repeat([]string{"?"}, len(cols))
	query := fmt.Sprintf(
		"INSERT INTO %s (%s) VALUES (%s)",
		table,
		strings.Join(cols, ", "),
		strings.Join(placeholders, ", "),
	)

	res, err := db.Exec(query, ptrs...)
	if err != nil {
		return
	}
	newID, err := res.LastInsertId()
	id = uint(newID)
	return
}

func (db *DB) Delete(src Model, where string, args ...any) error {
	table := src.Table()
	query := fmt.Sprintln("DELETE FROM", table, "WHERE", where)
	_, err := db.Exec(query, args...)
	return err
}

func (db *DB) Update(src Model, where string, args ...any) error {
	if where == "" {
		return errors.New("UPDATE: WHERE query must not be empty")
	}
	table := src.Table()
	cols, ptrs, err := getFields(src, true)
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
	ptrs = append(ptrs, args...)
	_, err = db.Exec(query, ptrs...)
	return err
}

func FetchAll[T Model](db *DB, query string, args ...any) (result []T, err error) {
	var zero T
	table := zero.Table()

	t := reflect.TypeOf(zero)
	var samplePtr any
	if t.Kind() == reflect.Ptr {
		samplePtr = reflect.New(t.Elem()).Interface()
	} else {
		samplePtr = reflect.New(t).Interface()
	}

	cols, _, err := getFields(samplePtr, false)
	if err != nil {
		return nil, err
	}

	finalQuery := "SELECT " + strings.Join(cols, ", ") + " FROM " + table + " " + query
	rows, err := db.Query(finalQuery, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var inst any
		if t.Kind() == reflect.Ptr {
			inst = reflect.New(t.Elem()).Interface()
		} else {
			inst = reflect.New(t).Interface()
		}

		_, ptrs, err := getFields(inst, false)
		if err != nil {
			return nil, err
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}

		if t.Kind() == reflect.Ptr {
			result = append(result, inst.(T))
		} else {
			result = append(result, reflect.ValueOf(inst).Elem().Interface().(T))
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

func (db *DB) UpdateOrCreate(obj Model, where string, args ...any) error {
	if where == "" {
		return errors.New("updateorcreate: WHERE must be not empty")
	}

	// create a fresh *T of the same type as obj
	t := reflect.TypeOf(obj)
	if t.Kind() != reflect.Ptr {
		return errors.New("Model must be a pointer to struct")
	}
	newObj := reflect.New(t.Elem()).Interface().(Model)

	// try to fetch an existing row into the fresh instance
	err := db.Fetch(newObj, where, args...)
	if errors.Is(err, sql.ErrNoRows) {
		_, err = db.Create(obj)
		return err
	}
	if err != nil {
		return err
	}

	return db.Update(obj, where, args...)
}

func getFields(src any, guard bool) (cols []string, ptrs []any, err error) {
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

	rt := rv.Type()
	for i := 0; i < rt.NumField(); i++ {
		fld := rt.Field(i)
		dbTag := fld.Tag.Get("db")
		skip := fld.Tag.Get("dbguarded") == "true"
		if dbTag == "" || (skip && guard) {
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
