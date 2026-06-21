package open_meteo

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/BOBS332/wether/internal/provider"
)

type client struct {
	httpClient *http.Client
}

type Response struct {
	Current struct {
		Time          string  `json:"time"`
		Temperature2m float64 `json:"temperature_2m"`
		WindSpeed     float64 `json:"wind_speed_10m"`
	}
}

func NewClient(httpClient *http.Client) *client {
	return &client{
		httpClient: httpClient,
	}
}

func (c *client) GetWeather(ctx context.Context, lat, long float64) (provider.MeteoResult, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("https://api.open-meteo.com/v1/forecast?latitude=%f&longitude=%f&current=temperature_2m,wind_speed_10m", lat, long), nil)
	if err != nil {
		return provider.MeteoResult{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return provider.MeteoResult{}, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return provider.MeteoResult{}, fmt.Errorf("status code %d", res.StatusCode)
	}

	openmeteo := Response{}
	err = json.NewDecoder(res.Body).Decode(&openmeteo)
	if err != nil {
		return provider.MeteoResult{}, err
	}

	return provider.MeteoResult{
		Time:          openmeteo.Current.Time,
		Temperature2m: openmeteo.Current.Temperature2m,
		WindSpeed:     openmeteo.Current.WindSpeed,
	}, nil
}
