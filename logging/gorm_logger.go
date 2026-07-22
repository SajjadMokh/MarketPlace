package logging

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

type GormZapLogger struct {
	ZapLogger     *zap.SugaredLogger
	SlowThreshold time.Duration
	LogLevel      gormlogger.LogLevel
}

func NewGormZapLogger(zapLogger *zap.SugaredLogger, slowThreshold time.Duration) gormlogger.Interface {
	return &GormZapLogger{
		ZapLogger:     zapLogger,
		SlowThreshold: slowThreshold,
		LogLevel:      getGormLogLevel(),
	}
}

func (l *GormZapLogger) LogMode(level gormlogger.LogLevel) gormlogger.Interface {
	newLogger := *l
	newLogger.LogLevel = level
	return &newLogger
}// گورم بتونه لاگ لول رو عوض بکنه

func (l *GormZapLogger) Info(ctx context.Context, msg string, data ...interface{}) {
	if l.LogLevel >= gormlogger.Info {
		l.ZapLogger.Infow("gorm info",
			"message", formatGormMessage(msg, data...),
		)
	}
}

func (l *GormZapLogger) Warn(ctx context.Context, msg string, data ...interface{}) {
	if l.LogLevel >= gormlogger.Warn {
		l.ZapLogger.Warnw("gorm warning",
			"message", formatGormMessage(msg, data...),
		)
	}
}

func (l *GormZapLogger) Error(ctx context.Context, msg string, data ...interface{}) {
	if l.LogLevel >= gormlogger.Error {
		l.ZapLogger.Errorw("gorm error",
			"message", formatGormMessage(msg, data...),
		)
	}
}

func (l *GormZapLogger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	if l.LogLevel == gormlogger.Silent {
		return
	}

	elapsed := time.Since(begin)
	sql, rows := fc()

	switch {
	case err != nil && l.LogLevel >= gormlogger.Error && !errors.Is(err, gorm.ErrRecordNotFound):
		l.ZapLogger.Errorw("database query error",
			"sql", sql,
			"rows", rows,
			"duration_ms", elapsed.Milliseconds(),
			"error", err,
		)

	case l.SlowThreshold != 0 && elapsed > l.SlowThreshold && l.LogLevel >= gormlogger.Warn:
		l.ZapLogger.Warnw("slow database query detected",
			"sql", sql,
			"rows", rows,
			"duration_ms", elapsed.Milliseconds(),
			"threshold_ms", l.SlowThreshold.Milliseconds(),
		)

	case shouldLogGormQueries() && l.LogLevel >= gormlogger.Info:
		l.ZapLogger.Debugw("database query executed",
			"sql", sql,
			"rows", rows,
			"duration_ms", elapsed.Milliseconds(),
		)
	}
}

func getGormLogLevel() gormlogger.LogLevel {
	level := strings.ToLower(strings.TrimSpace(os.Getenv("GORM_LOG_LEVEL")))

	switch level {
	case "silent":
		return gormlogger.Silent
	case "error":
		return gormlogger.Error
	case "warn":
		return gormlogger.Warn
	case "info":
		return gormlogger.Info
	default:
		return gormlogger.Warn
	}
}

func shouldLogGormQueries() bool {
	return strings.ToLower(strings.TrimSpace(os.Getenv("GORM_LOG_QUERIES"))) == "true"
}

func formatGormMessage(msg string, data ...interface{}) string {
	if len(data) == 0 {
		return msg
	}

	return fmt.Sprintf(msg, data...)
}
