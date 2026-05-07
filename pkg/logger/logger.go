package logger

import (
	"encoding/json"
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/ai-codereview/pro/pkg/config"
)

var log *zap.Logger

// DBLogHook 可由外部注册，用于将日志持久化到数据库
var DBLogHook func(level, module, message, context string)

type dbCore struct {
	zapcore.LevelEnabler
}

func (c *dbCore) With(fields []zapcore.Field) zapcore.Core { return c }

func (c *dbCore) Check(entry zapcore.Entry, ce *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	if c.Enabled(entry.Level) {
		return ce.AddCore(entry, c)
	}
	return ce
}

func (c *dbCore) Write(entry zapcore.Entry, fields []zapcore.Field) error {
	if DBLogHook == nil {
		return nil
	}
	module := entry.LoggerName
	if module == "" {
		module = "app"
	}
	ctx := ""
	if len(fields) > 0 {
		enc := zapcore.NewMapObjectEncoder()
		for _, f := range fields {
			f.AddTo(enc)
		}
		if b, err := json.Marshal(enc.Fields); err == nil {
			ctx = string(b)
		}
	}
	DBLogHook(entry.Level.String(), module, entry.Message, ctx)
	return nil
}

func (c *dbCore) Sync() error { return nil }

func Init(cfg *config.LogConfig) error {
	level := parseLevel(cfg.Level)

	encoderCfg := zap.NewProductionEncoderConfig()
	encoderCfg.TimeKey = "time"
	encoderCfg.EncodeTime = zapcore.ISO8601TimeEncoder
	encoderCfg.EncodeLevel = zapcore.CapitalLevelEncoder

	consoleEncoder := zapcore.NewConsoleEncoder(encoderCfg)
	jsonEncoder := zapcore.NewJSONEncoder(encoderCfg)

	consoleCore := zapcore.NewCore(consoleEncoder, zapcore.AddSync(os.Stdout), level)

	var cores []zapcore.Core
	cores = append(cores, consoleCore)

	if cfg.Filename != "" {
		if err := os.MkdirAll("logs", 0755); err == nil {
			f, err := os.OpenFile(cfg.Filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
			if err == nil {
				fileCore := zapcore.NewCore(jsonEncoder, zapcore.AddSync(f), level)
				cores = append(cores, fileCore)
			}
		}
	}

	if cfg.DBLog {
		cores = append(cores, &dbCore{LevelEnabler: zap.NewAtomicLevelAt(zapcore.WarnLevel)})
	}

	core := zapcore.NewTee(cores...)
	log = zap.New(core, zap.AddCaller(), zap.AddCallerSkip(1))
	return nil
}

func parseLevel(l string) zapcore.Level {
	switch l {
	case "debug":
		return zapcore.DebugLevel
	case "info":
		return zapcore.InfoLevel
	case "warn":
		return zapcore.WarnLevel
	case "error":
		return zapcore.ErrorLevel
	default:
		return zapcore.InfoLevel
	}
}

func Named(name string) *zap.Logger {
	if log == nil {
		l, _ := zap.NewDevelopment()
		return l.Named(name)
	}
	return log.Named(name)
}

func Debug(msg string, fields ...zap.Field) {
	if log != nil {
		log.Debug(msg, fields...)
	}
}

func Info(msg string, fields ...zap.Field) {
	if log != nil {
		log.Info(msg, fields...)
	}
}

func Warn(msg string, fields ...zap.Field) {
	if log != nil {
		log.Warn(msg, fields...)
	}
}

func Error(msg string, fields ...zap.Field) {
	if log != nil {
		log.Error(msg, fields...)
	}
}

func Fatal(msg string, fields ...zap.Field) {
	if log != nil {
		log.Fatal(msg, fields...)
	}
}

func Sync() error {
	if log != nil {
		return log.Sync()
	}
	return nil
}
