package db

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

func Create(dbPath string) (db *sql.DB, err error) {
	db, err = sql.Open("sqlite3", dbPath)
	if err != nil {
		return
	}
	tables := []string{
		createTable(
			`users`,
			`id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
			name text NOT NULL UNIQUE,
			email text NOT NULL UNIQUE,
			password text NOT NULL`),
		createTable(
			`posts`,
			`id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
			title text NOT NULL,
			posted_by INTEGER NOT NULL,
			posted_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			body text,
			FOREIGN KEY (posted_by) REFERENCES users(id)`),
		createTable(
			`likes`,
			`user_id INTEGER NOT NULL,
			post_id INTEGER NOT NULL,
			type    INTEGER NOT NULL,
			PRIMARY KEY (user_id, post_id),
			FOREIGN KEY (user_id) REFERENCES users(id),
			FOREIGN KEY (post_id) REFERENCES posts(id)`),
		createTable(
			`tags`,
			`id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
			name text NOT NULL UNIQUE`),
		createTable(
			`post_tags`,
			`post_id INTEGER NOT NULL,
			tag_id INTEGER NOT NULL,
			PRIMARY KEY (post_id, tag_id),
			FOREIGN KEY (post_id) REFERENCES posts(id),
			FOREIGN KEY (tag_id) REFERENCES tags(id)`),
	}
	for i, query := range tables {
		_, err = db.Exec(query)
		if err != nil {
			return nil, fmt.Errorf("error creating table %d: %w", i+1, err)
		}
	}

	createUser := `
	insert into users (name, email, password) values ("akimka", "mail@example.com", "12345678")`
	_, err = db.Exec(createUser)
	return
}

func createTable(table, fields string) string {
	dropQuery := "drop table if exists " + table + ";"
	if !drop {
		dropQuery = ""
	}
	str := fmt.Sprintln(dropQuery, "create table if not exists", table, "(", fields, ");")
	return str
}

const drop = true
