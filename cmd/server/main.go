package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	layout "github.com/BOBS332/wether/internal/client/http/layout"
	meteo "github.com/BOBS332/wether/internal/client/http/meteo"
	"github.com/jackc/pgx/v5/pgxpool"
)

const httpPort = ":3000"

func envOrDefault(key, def string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return def
}

func buildConnStr() string {
	dbHost := envOrDefault("DB_HOST", "localhost")
	dbPort := envOrDefault("DB_PORT", "5432")
	dbUser := envOrDefault("DB_USER", "andk228")
	dbPassword := envOrDefault("DB_PASSWORD", "password")
	dbName := envOrDefault("DB_NAME", "weather")

	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s", dbUser, dbPassword, dbHost, dbPort, dbName)
}

type MeteoValues struct {
	Name        string    `db:"name"`
	Timestamp   time.Time `db:"timestamp"`
	Temperature float64   `db:"temperature"`
	WindSpeed   float64   `db:"windspeed"`
}

func main() {
	var poolConn *pgxpool.Pool
	var err error

	ctx := context.Background()
	poolConn, err = connectToPooledDBWithRetry(ctx, buildConnStr(), 10, 5*time.Second)
	if err != nil {
		panic(err)
	}

	defer poolConn.Close()

	err = createTable(ctx, poolConn)
	if err != nil {
		panic(err)
	}

	cityQueue := make(chan string, 100)

	r := startEndpointUpdater(ctx, poolConn, cityQueue)

	// build HTTP clients and provider adapters
	httpClient := &http.Client{Timeout: 10 * time.Second}
	layoutClient := layout.NewClient(httpClient)
	meteoClient := meteo.NewClient(httpClient)

	err = startCron(ctx, poolConn, cityQueue, layoutClient, meteoClient)
	if err != nil {
		log.Fatal(err)
	}
	wg := sync.WaitGroup{}

	wg.Add(1)
	go func() {
		defer wg.Done()
		fmt.Println("Start server")
		err := http.ListenAndServe(httpPort, r)
		if err != nil {
			panic(err)
		}
	}()

	wg.Wait()
}
