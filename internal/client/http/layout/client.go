package geocoding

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
	Name      string  `json:"name"`
	Country   string  `json:"country"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

func NewClient(httpClient *http.Client) *client {
	return &client{
		httpClient: httpClient,
	}
}

func (c *client) GetLayout(ctx context.Context, city string) (provider.LayoutResult, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("https://geocoding-api.open-meteo.com/v1/search?name=%s&count=1&language=ru&format=json", city), nil)
	if err != nil {
		return provider.LayoutResult{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return provider.LayoutResult{}, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return provider.LayoutResult{}, fmt.Errorf("status code %d", res.StatusCode)
	}

	var layoutResp struct {
		Results []Response `json:"results"`
	}

	err = json.NewDecoder(res.Body).Decode(&layoutResp)
	if err != nil {
		return provider.LayoutResult{}, err
	}

	if len(layoutResp.Results) == 0 {
		return provider.LayoutResult{}, fmt.Errorf("no geocoding results for %q", city)
	}

	r := layoutResp.Results[0]
	return provider.LayoutResult{
		Name:      r.Name,
		Country:   r.Country,
		Latitude:  r.Latitude,
		Longitude: r.Longitude,
	}, nil
}
