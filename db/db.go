package db

import (
	"context"
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

type DB struct {
	db *sql.DB
}

func NewDB(ctx context.Context, connectionString string) *DB {
	db, err := sql.Open("postgres", connectionString)
	if err != nil {
		log.Fatal(err)
	}
	return &DB{db: db}
}

func (d *DB) Close() error {
	return d.db.Close()
}
