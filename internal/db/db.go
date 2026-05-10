package db

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/lib/pq"
)

func Connect(dsn string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("открытие БД: %w", err)
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("проверка соединения с БД: %w", err)
	}
	return db, nil
}

func RunMigrations(db *sql.DB) error {
	data, err := os.ReadFile("migrations/001_init.sql")
	if err != nil {
		return fmt.Errorf("чтение файла миграции: %w", err)
	}
	_, err = db.Exec(string(data))
	return err
}
