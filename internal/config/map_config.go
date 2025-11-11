package config

// map
type MapConfig struct {
	InitialState MapInitialState `toml:"initialState" yaml:"initialState"`
	BaseLayer    MapBaseLayer    `toml:"baseLayer" yaml:"baseLayer"`
}

type MapInitialState struct {
	Longitude float64 `toml:"longitude" yaml:"longitude"`
	Latitude  float64 `toml:"latitude" yaml:"latitude"`
	Zoom      float64 `toml:"zoom" yaml:"zoom"`
}

type MapBaseLayer struct {
	Name     string `toml:"name" yaml:"name"`
	StyleUrl string `toml:"styleUrl" yaml:"styleUrl"`
}
