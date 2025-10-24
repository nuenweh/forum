package db

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

func Create(dbPath string, drop bool) (db *sql.DB, err error) {
	db, err = sql.Open("sqlite3", dbPath)
	if err != nil {
		return
	}

	_, err = db.Exec("PRAGMA foreign_keys = ON")
	if err != nil {
		return
	}

	createTable := tableQueryBuilder(drop)
	tables := []string{
		createTable(
			`users`,
			`id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
			name text NOT NULL UNIQUE COLLATE NOCASE,
			email text NOT NULL UNIQUE COLLATE NOCASE,
			password text NOT NULL`),
		createTable(
			`posts`,
			`id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
			title text,
			body text,
			parent_id INTEGER,
			posted_by INTEGER NOT NULL,
			posted_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (posted_by) REFERENCES users(id) ON DELETE CASCADE`),
		createTable(
			`post_reactions`,
			`user_id INTEGER NOT NULL,
			post_id INTEGER NOT NULL,
			is_dislike    BOOLEAN NOT NULL,
			PRIMARY KEY (user_id, post_id),
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
			FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE`),
		createTable(
			`tags`,
			`id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
			name text NOT NULL UNIQUE COLLATE NOCASE`),
		createTable(
			`post_tags`,
			`post_id INTEGER NOT NULL,
			tag_id INTEGER NOT NULL,
			PRIMARY KEY (post_id, tag_id),
			FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
			FOREIGN KEY (tag_id) REFERENCES tags(id) ON DELETE CASCADE`),
		createTable(
			`sessions`,
			`user_id INTEGER NOT NULL,
			token TEXT NOT NULL UNIQUE,
			expires_at DATETIME NOT NULL,
			PRIMARY KEY (user_id),
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE`),
	}
	for i, query := range tables {
		_, err = db.Exec(query)
		if err != nil {
			return nil, fmt.Errorf("error creating table #%d: %w", i+1, err)
		}
	}

	return
}

func tableQueryBuilder(drop bool) func(string, string) string {
	return func(table, fields string) string {
		var dropQuery string
		if drop {
			dropQuery = fmt.Sprintf("DROP TABLE IF EXISTS %s;", table)
		}
		return fmt.Sprintln(dropQuery, "CREATE TABLE IF NOT EXISTS", table, "(", fields, ");")
	}

}
