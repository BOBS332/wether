package provider

import "context"

type Layout interface {
	GetLayout(ctx context.Context, city string) (LayoutResult, error)
}

type MeteoProvider interface {
	GetWeather(ctx context.Context, lat, lon float64) (MeteoResult, error)
}
