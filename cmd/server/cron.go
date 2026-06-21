package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/BOBS332/wether/internal/provider"
	"github.com/jackc/pgx/v5/pgxpool"
)

func startCron(ctx context.Context, pool *pgxpool.Pool, cityQueue <-chan string, layout provider.Layout, meteo provider.MeteoProvider) error {
	httpClient := &http.Client{
		Timeout: 10 * time.Second,
	}

	_ = httpClient // kept in case adapters need it elsewhere

	worker := func(id int) {
		for {
			select {
			case <-ctx.Done():
				return
			case city := <-cityQueue:
				resp, err := layout.GetLayout(ctx, city)
				if err != nil {
					log.Printf("worker %d: layout error for %s: %v", id, city, err)
					continue
				}

				meteoresp, err := meteo.GetWeather(ctx, resp.Latitude, resp.Longitude)
				if err != nil {
					log.Printf("worker %d: meteo error for %s: %v", id, city, err)
					continue
				}

				timestamp, err := time.Parse("2006-01-02T15:04", meteoresp.Time)
				if err != nil {
					log.Printf("worker %d: time parse error for %s: %v", id, city, err)
					continue
				}

				_, err = pool.Exec(ctx, "INSERT INTO meteovalues (city, timestamp, temperature, windspeed) VALUES ($1, $2, $3, $4)",
					city, timestamp, meteoresp.Temperature2m, meteoresp.WindSpeed)
				if err != nil {
					log.Printf("worker %d: db insert error for %s: %v", id, city, err)
				}
			}
		}
	}

	numWorkers := 5
	for i := range numWorkers {
		go worker(i)
	}

	fmt.Printf("Started %d cron workers\n", numWorkers)
	return nil
}
