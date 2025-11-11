package logger

type Logger interface {
	Info(string, ...interface{})
	Error(string, ...interface{})
	Debug(string, ...interface{})
	Warn(string, ...interface{})
	Fatal(string, ...interface{})

	Infof(string, ...interface{})
	Errorf(string, ...interface{})
	Debugf(string, ...interface{})
	Warnf(string, ...interface{})
	Fatalf(string, ...interface{})
}

type LoggerConfig struct {
	Level     string        `toml:"level" yaml:"level"` // debug, info, warn, error
	Output    string        `toml:"output" yaml:"output"`
	File      LogFileConfig `toml:"file" yaml:"file"`
	SkipPaths []string      `toml:"skipPaths" yaml:"skipPaths"`
}

type LogFileConfig struct {
	Path       string `toml:"path" yaml:"path"`
	MaxSize    int    `toml:"maxSize" yaml:"maxSize"`
	MaxBackups int    `toml:"maxBackups" yaml:"maxBackups"`
	MaxAge     int    `toml:"maxAge" yaml:"maxAge"`
	Compress   bool   `toml:"compress" yaml:"compress"`
}
