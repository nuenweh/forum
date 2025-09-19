package db

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

func Create(dbPath string) error {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	tables := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
			username text NOT NULL UNIQUE,
			email text NOT NULL UNIQUE,
			password text NOT NULL,
			full_name text NOT NULL
      );`,
		`CREATE TABLE IF NOT EXISTS posts (
			id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
			title text NOT NULL,
			posted_by INTEGER NOT NULL,
			posted_at DATETIME NOT NULL,
			body text,
			FOREIGN KEY (posted_by) REFERENCES users(id)
	   );`,
		`CREATE TABLE IF NOT EXISTS likes (
			user_id INTEGER NOT NULL,
			post_id INTEGER NOT NULL,
			type    INTEGER NOT NULL,
			PRIMARY KEY (user_id, post_id),
			FOREIGN KEY (user_id) REFERENCES users(id),
			FOREIGN KEY (post_id) REFERENCES posts(id)
		);`,
		`CREATE TABLE IF NOT EXISTS tags (
			id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
			name text NOT NULL UNIQUE
		);`,
		`CREATE TABLE IF NOT EXISTS post_tags (
			post_id INTEGER NOT NULL,
			tag_id INTEGER NOT NULL,
			PRIMARY KEY (post_id, tag_id),
			FOREIGN KEY (post_id) REFERENCES posts(id),
			FOREIGN KEY (tag_id) REFERENCES tags(id)
      );`,
		`CREATE TABLE IF NOT EXISTS user_tokens (
			user_id INTEGER NOT NULL PRIMARY KEY,
			token TEXT NOT NULL UNIQUE,
			created_at TEXT NOT NULL DEFAULT (datetime('now'))
		);`,
	}
	for i, query := range tables {
		_, err = db.Exec(query)
		if err != nil {
			return fmt.Errorf("error creating table %d: %w", i, err)
		}
	}
	return nil
}

func dropCreate(table, fields string) string {
	return fmt.Sprintln("drop table if not exists", table, "create table if not exists", table, "(", fields, ");")
}
