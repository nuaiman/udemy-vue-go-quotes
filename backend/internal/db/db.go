package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func InitDB() {
	err := os.MkdirAll("./sqlite", os.ModePerm)
	if err != nil {
		log.Fatalf("Failed to create database directory: %v", err)
	}

	db, err := sql.Open("sqlite", "./sqlite/api.db")
	if err != nil {
		log.Fatalf("Failed to connect to databse: %v", err)
	}

	DB = db

	pragmas := []string{
		"PRAGMA journal_mode = WAL;",
		"PRAGMA busy_timeout = 5000;",
		"PRAGMA foreign_keys = ON;",
		"PRAGMA synchronous = NORMAL;",
	}

	for _, p := range pragmas {
		_, err := DB.Exec(p)
		if err != nil {
			log.Fatalf("Failed to execute %s: %v", p, err)
		}
	}

	err = createTables()
	if err != nil {
		log.Fatalf("Failed to create tables: %v", err)
	}

	fmt.Println("Database was created, with all the tables")
}

func CloseDB() {
	err := DB.Close()
	if err != nil {
		fmt.Println("Error closing DB:", err)
	} else {
		fmt.Println("DB closed")
	}
}

func createTables() error {
	createUsersTable := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT UNIQUE NOT NULL,
		password TEXT NOT NULL,
		refresh_token TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	_, err := DB.Exec(createUsersTable)
	if err != nil {
		return fmt.Errorf("Failed to create users table: %w", err)
	}

	createPostsTable := `
	CREATE TABLE IF NOT EXISTS posts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		title TEXT NOT NULL,
		body TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = DB.Exec(createPostsTable)
	if err != nil {
		return fmt.Errorf("Failed to create posts table: %w", err)
	}

	createPostsLikesTable := `
	CREATE TABLE IF NOT EXISTS post_likes (
		user_id INTEGER NOT NULL,
		post_id INTEGER NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY(user_id, post_id),
		FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE,
		FOREIGN KEY(post_id) REFERENCES posts(id) ON DELETE CASCADE
	);`

	_, err = DB.Exec(createPostsLikesTable)
	if err != nil {
		return fmt.Errorf("Failed to create post likes table: %w", err)
	}

	indexes := []string{
		`CREATE INDEX IF NOT EXISTS idx_posts_user_id ON posts(user_id);`,
		`CREATE INDEX IF NOT EXISTS idx_post_likes_post_id ON post_likes(post_id);`,
		`CREATE INDEX IF NOT EXISTS idx_post_likes_user_id ON post_likes(user_id);`,
	}

	for _, idx := range indexes {
		_, err := DB.Exec(idx)
		if err != nil {
			return fmt.Errorf("error creating index: %w", err)
		}
	}

	return nil
}
