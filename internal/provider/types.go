package provider

type LayoutResult struct {
	Name      string
	Country   string
	Latitude  float64
	Longitude float64
}

type MeteoResult struct {
	Time          string
	Temperature2m float64
	WindSpeed     float64
}
