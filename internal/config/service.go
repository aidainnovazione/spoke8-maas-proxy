package config

type ServiceConfig struct {
	Production          bool     `toml:"production" yaml:"production"`
	Host                string   `toml:"host" yaml:"host"`
	ServerBindAddr      string   `toml:"serverBindAddr" yaml:"serverBindAddr"`
	Port                int64    `toml:"port" yaml:"port"`
	OpenMsg             string   `toml:"openMsg" yaml:"openMsg"`
	StaticResourcesPath string   `toml:"staticResourcesPath" yaml:"staticResourcesPath"`
	EnableTLS           bool     `toml:"enableTLS" yaml:"enableTLS"`
	CertPath            string   `toml:"certPath" yaml:"certPath"`
	KeyPath             string   `toml:"keyPath" yaml:"keyPath"`
	UseHash             bool     `toml:"useHash" yaml:"useHash"`
	SkipUrls            []string `toml:"skipUrls" yaml:"skipUrls"`
	Title               string   `toml:"title" yaml:"title"`
	AllowedOrigins      []string `toml:"allowedOrigins" yaml:"allowedOrigins"`
}
