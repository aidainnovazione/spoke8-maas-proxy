package logger

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

type ZapLogger struct {
	Instance *zap.Logger
}

func NewZapLogger(cfg LoggerConfig) (*ZapLogger, error) {
	var zapLevel zapcore.Level
	switch cfg.Level {
	case "debug":
		zapLevel = zap.DebugLevel
	case "info":
		zapLevel = zap.InfoLevel
	case "warn":
		zapLevel = zap.WarnLevel
	case "error":
		zapLevel = zap.ErrorLevel
	case "fatal":
		zapLevel = zap.FatalLevel
	default:
		zapLevel = zap.InfoLevel
	}

	var core zapcore.Core

	// Configure output: stdout, file, or both
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.TimeKey = "timestamp"
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	consoleEncoder := zapcore.NewConsoleEncoder(encoderConfig)

	if cfg.Output == "file" {
		// Lumberjack setup for log file rotation
		lumberjackLogger := &lumberjack.Logger{
			Filename:   cfg.File.Path,
			MaxSize:    cfg.File.MaxSize,    // in megabytes
			MaxBackups: cfg.File.MaxBackups, // number of backups
			MaxAge:     cfg.File.MaxAge,     // in days
			Compress:   cfg.File.Compress,   // compress with gzip
		}

		fileWriter := zapcore.AddSync(lumberjackLogger)
		fileEncoder := zapcore.NewJSONEncoder(encoderConfig)

		// Combine console and file
		core = zapcore.NewTee(
			zapcore.NewCore(consoleEncoder, zapcore.AddSync(zapcore.Lock(os.Stdout)), zapLevel),
			zapcore.NewCore(fileEncoder, fileWriter, zapLevel),
		)
	} else {
		// Console only
		core = zapcore.NewCore(consoleEncoder, zapcore.AddSync(os.Stdout), zapLevel)
	}

	logger := zap.New(core)

	return &ZapLogger{Instance: logger}, nil
}

func (l *ZapLogger) Debug(msg string, args ...interface{}) {
	if len(args) == 0 {
		l.Instance.Sugar().Debug(msg)
		return
	}
	l.Instance.Sugar().Debugf(msg, args...)
}

func (l *ZapLogger) Info(msg string, args ...interface{}) {
	if len(args) == 0 {
		l.Instance.Sugar().Info(msg)
		return
	}
	l.Instance.Sugar().Infof(msg, args...)
}

func (l *ZapLogger) Warn(msg string, args ...interface{}) {
	if len(args) == 0 {
		l.Instance.Sugar().Warn(msg)
		return
	}
	l.Instance.Sugar().Warnf(msg, args...)
}

func (l *ZapLogger) Error(msg string, args ...interface{}) {
	if len(args) == 0 {
		l.Instance.Sugar().Error(msg)
		return
	}
	l.Instance.Sugar().Errorf(msg, args...)
}

func (l *ZapLogger) Fatal(msg string, args ...interface{}) {
	if len(args) == 0 {
		l.Instance.Sugar().Fatal(msg)
		return
	}
	l.Instance.Sugar().Fatalf(msg, args...)
}
