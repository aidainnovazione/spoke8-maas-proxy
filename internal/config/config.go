package config

import (
	"fmt"
	"log"
	"maas-proxy/pkg/logger"
	"os"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

var config Configuration

const (
	defaultConfigFilePath      = "res/configuration.yaml"
	defaultStaticResourcesPath = "web"
	defaultPort                = 8080
)

type Configuration struct {
	Service ServiceConfig `toml:"service" yaml:"service"`

	Log            logger.LoggerConfig     `toml:"log" yaml:"log"`
	Authentication Authentication          `toml:"authentication" yaml:"authentication"`
	Clients        map[string]ClientConfig `toml:"clients" yaml:"clients"`
	Map            MapConfig               `toml:"map" yaml:"map"`
	UiSettings     UiSettingsConfig        `toml:"uiSettings" yaml:"uiSettings"`
}

func LoadConfig() error {
	var filePath string
	pflag.StringVarP(&filePath, "conf", "c", defaultConfigFilePath, fmt.Sprintf("Specify local configuration file path. default: %s", defaultConfigFilePath))
	pflag.StringVarP(&config.Service.StaticResourcesPath, "static", "s", defaultStaticResourcesPath, fmt.Sprintf("Specify static web configuration folder path. default: %s", defaultStaticResourcesPath))
	pflag.Int64VarP(&config.Service.Port, "port", "p", defaultPort, fmt.Sprintf("Specify the port to listen on. default: %d", defaultPort))

	pflag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage of %s:\n", os.Args[0])
		pflag.PrintDefaults()
	}

	pflag.Parse()

	// Initialize Viper
	v := viper.New()

	// Set default values for config keys (optional but recommended)
	v.SetDefault("Service.StaticResourcesPath", defaultStaticResourcesPath)
	v.SetDefault("Service.Port", defaultPort)
	v.SetDefault("Service.SkipUrls", []string{"/api/health", "/api/config"})

	// Bind flags to Viper keys
	if err := v.BindPFlag("Service.StaticResourcesPath", pflag.Lookup("static")); err != nil {
		return fmt.Errorf("failed to bind flag: %w", err)
	}
	if err := v.BindPFlag("Service.Port", pflag.Lookup("port")); err != nil {
		return fmt.Errorf("failed to bind flag: %w", err)
	}

	// Load the configuration file
	v.SetConfigFile(filePath)
	log.Printf("Loading configuration from: %s\n", filePath)
	if err := v.ReadInConfig(); err != nil {
		return fmt.Errorf("failed to read configuration file: %w", err)
	}
	log.Printf("Config file used: %s\n", v.ConfigFileUsed())

	// Override configuration with flags (Viper automatically handles this)
	// Unmarshal the configuration into the Configuration struct
	if err := v.Unmarshal(&config); err != nil {
		return fmt.Errorf("failed to unmarshal configuration: %w", err)
	}

	return nil
}

// GetConfig returns the loaded configuration.
func GetConfig() *Configuration {
	return &config
}
