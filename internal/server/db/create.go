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
			`post_reactions`,
			`user_id INTEGER NOT NULL,
			post_id INTEGER NOT NULL,
			is_dislike    BOOLEAN NOT NULL,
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
		createTable(
			`post_comments`,
			`body TEXT NOT NULL,
			post_id INTEGER NOT NULL,
			posted_by INTEGER NOT NULL,
			posted_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP`,
		),
		createTable(
			`comment_reactions`,
			`user_id INTEGER NOT NULL,
			comment_id INTEGER NOT NULL,
			is_dislike BOOLEAN NOT NULL,
			PRIMARY KEY (user_id, comment_id),
			FOREIGN KEY (user_id) REFERENCES users(id),
			FOREIGN KEY (comment_id) REFERENCES post_comments(id)`),
	}
	for i, query := range tables {
		_, err = db.Exec(query)
		if err != nil {
			return nil, fmt.Errorf("error creating table #%d: %w", i+1, err)
		}
	}

	indexComments := `CREATE INDEX idx_likes ON post_comments(post_id)`
	_, err = db.Exec(indexComments)
	if err != nil {
		return
	}

	createUser := `
	INSERT INTO USERS (name, email, password) VALUES ("akimka", "mail@example.com", "12345678")`
	createMaddie := `
	INSERT INTO USERS (name, email, password) VALUES ("maddie", "yeah@gmail.com", "12345678")`
	_, err = db.Exec(createUser)
	if err != nil {
		return
	}
	_, err = db.Exec(createMaddie)
	return
}

func createTable(table, fields string) string {
	dropQuery := "DROP TABLE IF EXISTS " + table + ";"
	if !drop {
		dropQuery = ""
	}
	str := fmt.Sprintln(dropQuery, "CREATE TABLE IF NOT EXISTS", table, "(", fields, ");")
	return str
}

const drop = true
