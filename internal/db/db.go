package db

import (
	"context"
	"database/sql"
	"time"

	_ "github.com/lib/pq"
)

func New(addr string, maxOpenConns, maxIdleCons int, maxIdleTime string) (*sql.DB, error) {
	db, error := sql.Open("postgres", addr)

	if error != nil {
		return nil, error
	}

	db.SetMaxOpenConns(maxOpenConns)
	db.SetMaxIdleConns(maxIdleCons)

	duration, errorDuration := time.ParseDuration(maxIdleTime)

	if errorDuration != nil {
		return nil, errorDuration
	}
	db.SetConnMaxIdleTime(duration)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*8)

	defer cancel()

	err := db.PingContext(ctx)

	if err != nil {
		return nil, err
	}

	return db, nil
}
