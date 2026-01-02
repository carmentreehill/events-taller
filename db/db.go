package db

import (
	"context"
	"database/sql"
	"log"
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
