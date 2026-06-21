package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func connectToDB(ctx context.Context, connStr string) (*pgx.Conn, error) {
	conn, err := pgx.Connect(ctx, connStr)
	if err != nil {
		return nil, err
	}

	return conn, nil
}

func connectToDBWithRetry(ctx context.Context, connStr string, attempts int, delay time.Duration) (*pgx.Conn, error) {
	var conn *pgx.Conn
	var err error

	for i := 1; i <= attempts; i++ {
		conn, err = connectToDB(ctx, connStr)
		if err == nil {
			return conn, nil
		}

		log.Printf("Postgres not ready yet (%d/%d): %v", i, attempts, err)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(delay):
		}
	}

	return nil, err
}

func createTable(ctx context.Context, conn *pgxpool.Pool) error {
	_, err := conn.Exec(ctx, "CREATE TABLE IF NOT EXISTS meteovalues (city TEXT, timestamp TIMESTAMPTZ, temperature FLOAT8, windspeed FLOAT8)")
	return err
}

func connectToPooledDB(ctx context.Context, connStr string) (*pgxpool.Pool, error) {
	dbpool, err := pgxpool.New(ctx, connStr)
	if err != nil {
		return nil, fmt.Errorf("unable to create connection pool: %w", err)
	}

	var greeting string
	err = dbpool.QueryRow(ctx, "select 'Success!'").Scan(&greeting)
	if err != nil {
		dbpool.Close()
		return nil, fmt.Errorf("query row failed: %w", err)
	}

	log.Println(greeting)

	return dbpool, nil
}

func connectToPooledDBWithRetry(ctx context.Context, connStr string, attempts int, delay time.Duration) (*pgxpool.Pool, error) {
	var dbpool *pgxpool.Pool
	var err error

	for i := 1; i <= attempts; i++ {
		dbpool, err = connectToPooledDB(ctx, connStr)
		if err == nil {
			return dbpool, nil
		}

		log.Printf("Postgres not ready yet (%d/%d): %v", i, attempts, err)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(delay):
		}
	}

	return nil, err
}
