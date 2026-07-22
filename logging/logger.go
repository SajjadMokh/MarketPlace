package logging

import (
	config "MarketPlace/config"
	"os"
	"strings"
	"sync"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

var (
	logger *zap.SugaredLogger
	base   *zap.Logger
	once   sync.Once // برای این که یک بار  مقدار دهی اولیه بشن
)

func InitLogger() {

	once.Do(func() {

		cfg := config.App.Logger

		_ = os.MkdirAll("logs", os.ModePerm)

		logWriter := &lumberjack.Logger{
			Filename:   "logs/logs.log",
			MaxSize:    100, // MB
			MaxBackups: 10,
			MaxAge:     30, // Days
			Compress:   true,
		}

		encoderConfig := zap.NewProductionEncoderConfig()

		encoderConfig.TimeKey = "timestamp"
		encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder// تنظیمات زمان

		fileEncoder := zapcore.NewJSONEncoder(encoderConfig)  // مشخص میکنه فرمت جیسون باشه

		level := parseLogLevel(cfg.Level)// گرفتن لول از  کانفیگ 

		core := zapcore.NewCore(
			fileEncoder,
			zapcore.AddSync(logWriter),
			level,
		)

		base = zap.New(
			core,
			zap.AddCaller(),//  محلی که لاگ اومده ثبت بشه
			zap.AddStacktrace(zapcore.ErrorLevel),
		)

		logger = base.Sugar().With(
			"service", cfg.ServiceName,
			"version", cfg.Version,
			"environment", cfg.Environment,
		)

	})

}

func parseLogLevel(level string) zapcore.Level {// رشته رو به زپ داخلی تبدیل میکنه

	switch strings.ToLower(strings.TrimSpace(level)) {

	case "debug":
		return zapcore.DebugLevel

	case "warn":
		return zapcore.WarnLevel

	case "error":
		return zapcore.ErrorLevel

	case "dpanic":
		return zapcore.DPanicLevel

	case "panic":
		return zapcore.PanicLevel

	default:
		return zapcore.InfoLevel
	}

}

func GetLogger() *zap.SugaredLogger {//  اگر لاگر نباشه اینیت صدا زده میشه

	if logger == nil {
		InitLogger()
	}

	return logger
}

func Sync() {

	if base != nil {
		_ = base.Sync()
	}

}