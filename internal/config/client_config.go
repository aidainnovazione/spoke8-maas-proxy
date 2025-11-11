package config

type ClientConfig struct {
	Url            string   `toml:"url" yaml:"url"`
	PathPrefix     string   `toml:"pathPrefix" yaml:"pathPrefix"`
	Authentication bool     `toml:"authentication" yaml:"authentication"`
	SkipPaths      []string `toml:"skipPaths" yaml:"skipPaths"`
}
