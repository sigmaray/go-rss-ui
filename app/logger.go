// Этот файл настраивает журнал приложения и записывает структурированные сообщения в stdout и Redis.
package app

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
	"go-rss-ui/config"
)

// Глобальный журнал и клиент Redis.
var (
	Logger      *zerolog.Logger
	RedisClient *redis.Client
	RedisCtx    context.Context
)

const redisLogsKey = "app:logs"

// RedisLogWriter реализует io.Writer для записи журналов в Redis.
type RedisLogWriter struct {
	client *redis.Client
	ctx    context.Context
	key    string
	maxLen int64
}

// Write сохраняет поддерживаемые структурированные записи в Redis и сообщает, что данные обработаны.
// Получатель w — средство записи в Redis; его клиент, ключ и лимит записей определяют хранение.
// Параметры:
// p содержит сериализованную структурированную запись журнала для записи в Redis.
func (w *RedisLogWriter) Write(p []byte) (n int, err error) {
	// Разобрать JSON, чтобы определить уровень журнала.
	var logData map[string]interface{}
	if err := json.Unmarshal(p, &logData); err != nil {
		return len(p), nil // Ignore parsing errors
	}

	// Оставить только уровни info и error.
	level, ok := logData["level"].(string)
	if !ok {
		return len(p), nil
	}

	if level == "info" || level == "error" {
		// Использовать конвейер для атомарности операций.
		pipe := w.client.Pipeline()
		pipe.LPush(w.ctx, w.key, string(p))
		pipe.LTrim(w.ctx, w.key, 0, w.maxLen-1)
		_, _ = pipe.Exec(w.ctx) // Ignore Redis errors to not block logging
	}

	return len(p), nil
}

// InitLogger настраивает zerolog со средством записи в Redis.
func InitLogger() {
	RedisCtx = context.Background()

	// Создать клиент Redis по URL или отдельным параметрам.
	opts, err := config.GetRedisOptions()
	if err != nil {
		tempLogger := zerolog.New(os.Stdout).With().
			Timestamp().
			Str("service", "go-rss-ui").
			Logger()
		tempLogger.Warn().Err(err).Msg("Failed to parse GO_RSS_UI_REDIS_URL; logging to stdout only")
		Logger = &tempLogger
		return
	}
	RedisClient = redis.NewClient(opts)

	// Проверить подключение к Redis.
	_, err = RedisClient.Ping(RedisCtx).Result()
	if err != nil {
		RedisClient = nil
		// Если Redis недоступен, записывать журнал только в stdout.
		tempLogger := zerolog.New(os.Stdout).With().
			Timestamp().
			Str("service", "go-rss-ui").
			Logger()
		tempLogger.Warn().Err(err).Msg("Failed to connect to Redis, logging to stdout only")
		Logger = &tempLogger
		return
	}

	// Создать средство записи в Redis.
	redisWriter := &RedisLogWriter{
		client: RedisClient,
		ctx:    RedisCtx,
		key:    redisLogsKey,
		maxLen: 1000,
	}

	// MultiWriter: записывать журнал и в stdout, и в Redis.
	multi := io.MultiWriter(
		zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.RFC3339},
		redisWriter,
	)

	logger := zerolog.New(multi).With().
		Timestamp().
		Str("service", "go-rss-ui").
		Logger()

	Logger = &logger
	Logger.Info().Msg("Logger initialized with Redis support")
}
