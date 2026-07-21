package logging

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type RedisHook struct {
	Logger *zap.SugaredLogger
}

func NewRedisHook(logger *zap.SugaredLogger) *RedisHook {
	return &RedisHook{
		Logger: logger,
	}
}

func (h *RedisHook) DialHook(next redis.DialHook) redis.DialHook {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		start := time.Now()
		conn, err := next(ctx, network, addr)
		duration := time.Since(start)

		if err != nil {
			h.Logger.Errorw("redis dial error",
				"network", network,
				"addr", addr,
				"duration_ms", duration.Milliseconds(),
				"error", err,
			)
			return nil, err
		}

		h.Logger.Debugw("redis dial success",
			"network", network,
			"addr", addr,
			"duration_ms", duration.Milliseconds(),
		)

		return conn, nil
	}
}

func (h *RedisHook) ProcessHook(next redis.ProcessHook) redis.ProcessHook {
	return func(ctx context.Context, cmd redis.Cmder) error {
		start := time.Now()
		err := next(ctx, cmd)
		duration := time.Since(start)

		commandName := strings.ToLower(cmd.FullName())

		if err != nil && err != redis.Nil {
			h.Logger.Errorw("redis command error",
				"command", commandName,
				"args", sanitizeRedisArgs(cmd),
				"duration_ms", duration.Milliseconds(),
				"error", err,
			)
			return err
		}

		h.Logger.Debugw("redis command executed",
			"command", commandName,
			"args", sanitizeRedisArgs(cmd),
			"duration_ms", duration.Milliseconds(),
		)

		return err
	}
}

func (h *RedisHook) ProcessPipelineHook(next redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return func(ctx context.Context, cmds []redis.Cmder) error {
		start := time.Now()
		err := next(ctx, cmds)
		duration := time.Since(start)

		sanitizedCommands := make([]map[string]interface{}, 0, len(cmds))

		for _, cmd := range cmds {
			sanitizedCommands = append(sanitizedCommands, map[string]interface{}{
				"command": strings.ToLower(cmd.FullName()),
				"args":    sanitizeRedisArgs(cmd),
			})
		}

		if err != nil {
			h.Logger.Errorw("redis pipeline error",
				"commands_count", len(cmds),
				"commands", sanitizedCommands,
				"duration_ms", duration.Milliseconds(),
				"error", err,
			)
			return err
		}

		h.Logger.Debugw("redis pipeline executed",
			"commands_count", len(cmds),
			"commands", sanitizedCommands,
			"duration_ms", duration.Milliseconds(),
		)

		return nil
	}
}

func sanitizeRedisArgs(cmd redis.Cmder) []interface{} {
	args := cmd.Args()
	if len(args) == 0 {
		return []interface{}{}
	}

	commandName := strings.ToLower(fmt.Sprint(args[0]))

	// دستورات خیلی حساس
	switch commandName {
	case "auth":
		return []interface{}{commandName, "***"}

	case "hello":
		return sanitizeRedisHelloArgs(args)

	case "set", "setex", "psetex":
		return sanitizeRedisSetArgs(args)

	case "get", "del", "exists", "ttl", "expire", "persist":
		return sanitizeRedisKeyOnlyArgs(args)

	case "hset", "hmset", "hget", "hmget", "hgetall", "hdel":
		return sanitizeRedisHashArgs(args)

	case "lpush", "rpush", "lpop", "rpop":
		return sanitizeRedisListArgs(args)

	case "publish":
		return sanitizeRedisPublishArgs(args)

	default:
		return sanitizeGenericRedisArgs(args)
	}
}

func sanitizeRedisHelloArgs(args []interface{}) []interface{} {
	sanitized := make([]interface{}, 0, len(args))

	for i := 0; i < len(args); i++ {
		current := strings.ToLower(fmt.Sprint(args[i]))

		sanitized = append(sanitized, args[i])

		if current == "auth" {
			if i+1 < len(args) {
				sanitized = append(sanitized, "***")
				i++
			}

			if i+1 < len(args) {
				sanitized = append(sanitized, "***")
				i++
			}
		}
	}

	return sanitized
}

func sanitizeRedisSetArgs(args []interface{}) []interface{} {
	if len(args) < 2 {
		return sanitizeGenericRedisArgs(args)
	}

	sanitized := make([]interface{}, 0, len(args))

	// command
	sanitized = append(sanitized, args[0])

	// key
	key := fmt.Sprint(args[1])
	sanitized = append(sanitized, maskSensitiveKey(key))

	// value
	if len(args) >= 3 {
		if isSensitiveKey(key) {
			sanitized = append(sanitized, "***")
		} else {
			sanitized = append(sanitized, "***")
		}
	}

	// options مثل EX 120
	for i := 3; i < len(args); i++ {
		sanitized = append(sanitized, args[i])
	}

	return sanitized
}

func sanitizeRedisKeyOnlyArgs(args []interface{}) []interface{} {
	sanitized := make([]interface{}, 0, len(args))

	for i, arg := range args {
		if i == 0 {
			sanitized = append(sanitized, arg)
			continue
		}

		key := fmt.Sprint(arg)
		sanitized = append(sanitized, maskSensitiveKey(key))
	}

	return sanitized
}

func sanitizeRedisHashArgs(args []interface{}) []interface{} {
	if len(args) < 2 {
		return sanitizeGenericRedisArgs(args)
	}

	sanitized := make([]interface{}, 0, len(args))

	// command
	sanitized = append(sanitized, args[0])

	// hash key
	key := fmt.Sprint(args[1])
	sanitized = append(sanitized, maskSensitiveKey(key))

	// بقیه field/valueها را حساس در نظر می‌گیریم
	for i := 2; i < len(args); i++ {
		if i%2 == 0 {
			sanitized = append(sanitized, args[i])
		} else {
			sanitized = append(sanitized, "***")
		}
	}

	return sanitized
}

func sanitizeRedisListArgs(args []interface{}) []interface{} {
	if len(args) < 2 {
		return sanitizeGenericRedisArgs(args)
	}

	sanitized := make([]interface{}, 0, len(args))

	// command
	sanitized = append(sanitized, args[0])

	// key
	key := fmt.Sprint(args[1])
	sanitized = append(sanitized, maskSensitiveKey(key))

	// values
	for i := 2; i < len(args); i++ {
		sanitized = append(sanitized, "***")
	}

	return sanitized
}

func sanitizeRedisPublishArgs(args []interface{}) []interface{} {
	if len(args) < 2 {
		return sanitizeGenericRedisArgs(args)
	}

	sanitized := make([]interface{}, 0, len(args))

	// command
	sanitized = append(sanitized, args[0])

	// channel
	sanitized = append(sanitized, args[1])

	// message
	if len(args) >= 3 {
		sanitized = append(sanitized, "***")
	}

	return sanitized
}

func sanitizeGenericRedisArgs(args []interface{}) []interface{} {
	sanitized := make([]interface{}, 0, len(args))

	for i, arg := range args {
		if i == 0 {
			sanitized = append(sanitized, strings.ToLower(fmt.Sprint(arg)))
			continue
		}

		value := fmt.Sprint(arg)

		if isSensitiveValue(value) {
			sanitized = append(sanitized, "***")
		} else {
			sanitized = append(sanitized, value)
		}
	}

	return sanitized
}

func maskSensitiveKey(key string) string {
	if isSensitiveKey(key) {
		parts := strings.Split(key, ":")

		if len(parts) <= 1 {
			return "***"
		}

		return parts[0] + ":***"
	}

	return key
}

func isSensitiveKey(key string) bool {
	key = strings.ToLower(key)

	sensitiveParts := []string{
		"otp",
		"token",
		"access",
		"refresh",
		"password",
		"pass",
		"auth",
		"secret",
		"session",
		"verification",
	}

	for _, part := range sensitiveParts {
		if strings.Contains(key, part) {
			return true
		}
	}

	return false
}

func isSensitiveValue(value string) bool {
	value = strings.ToLower(value)

	sensitiveParts := []string{
		"otp",
		"token",
		"access",
		"refresh",
		"password",
		"pass",
		"auth",
		"secret",
		"bearer",
		"session",
	}

	for _, part := range sensitiveParts {
		if strings.Contains(value, part) {
			return true
		}
	}

	return false
}
