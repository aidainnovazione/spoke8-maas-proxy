package config

type UiSettingsConfig struct {
	Url     string `toml:"url" yaml:"url"`
	Favicon string `toml:"favicon" yaml:"favicon"`
}
