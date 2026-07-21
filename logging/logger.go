package logging

import (
	"os"
	"sync"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	logger   *zap.SugaredLogger
	base     *zap.Logger
	logFile  *os.File
	once     sync.Once
)

func InitLogger() {
	once.Do(func() {
		_ = os.MkdirAll("logs", os.ModePerm)

		var err error
		logFile, err = os.OpenFile("logs/logs.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			panic(err)
		}

		encoderConfig := zap.NewProductionEncoderConfig()
		encoderConfig.TimeKey = "timestamp"
		encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

		fileEncoder := zapcore.NewJSONEncoder(encoderConfig)

		core := zapcore.NewCore(
			fileEncoder,
			zapcore.AddSync(logFile),
			zap.DebugLevel, // فقط فایل؛ هیچ خروجی کنسول ندارد
		)

		base = zap.New(core, zap.AddCaller(), zap.AddStacktrace(zap.ErrorLevel))
		logger = base.Sugar()
	})
}

func GetLogger() *zap.SugaredLogger {
	if logger == nil {
		InitLogger()
	}
	return logger
}

func Sync() {
	// ترتیب مهمه
	if base != nil {
		_ = base.Sync()
	}
	if logFile != nil {
		_ = logFile.Close()
	}
}
