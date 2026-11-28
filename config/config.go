// Этот файл загружает настройки приложения из переменных окружения и предоставляет типизированные параметры.
package config

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

// Load загружает переменные окружения из файла .env.
func Load() {
	// Попытаться загрузить файл .env; отсутствие файла не считается ошибкой.
	err := godotenv.Load()
	if err != nil {
		log.Printf("Warning: .env file not found, using environment variables or defaults")
	}
}

// GetDSN формирует строку DSN PostgreSQL из переменных окружения.
func GetDSN() string {
	// Сначала проверить, задан ли GO_RSS_UI_DATABASE_URL (он имеет приоритет).
	if dsn := os.Getenv("GO_RSS_UI_DATABASE_URL"); dsn != "" {
		return dsn
	}

	// Иначе сформировать DSN из отдельных параметров.
	host := GetEnvOrDefault("GO_RSS_UI_DB_HOST", "localhost")
	user := GetEnvOrDefault("GO_RSS_UI_DB_USER", "postgres")
	password := GetEnvOrDefault("GO_RSS_UI_DB_PASSWORD", "postgres")
	dbname := GetEnvOrDefault("GO_RSS_UI_DB_NAME", "go_rss_ui")
	port := GetEnvOrDefault("GO_RSS_UI_DB_PORT", "5432")
	sslmode := GetEnvOrDefault("GO_RSS_UI_DB_SSLMODE", "disable")
	timezone := GetEnvOrDefault("GO_RSS_UI_DB_TIMEZONE", "Asia/Shanghai")

	return fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=%s",
		host, user, password, dbname, port, sslmode, timezone)
}

// GetDBConfig возвращает отдельные параметры настройки базы данных.
func GetDBConfig() (host, user, password, dbname, port string) {
	host = GetEnvOrDefault("GO_RSS_UI_DB_HOST", "localhost")
	user = GetEnvOrDefault("GO_RSS_UI_DB_USER", "postgres")
	password = GetEnvOrDefault("GO_RSS_UI_DB_PASSWORD", "postgres")
	dbname = GetEnvOrDefault("GO_RSS_UI_DB_NAME", "go_rss_ui")
	port = GetEnvOrDefault("GO_RSS_UI_DB_PORT", "5432")
	return
}

// GetEnvOrDefault возвращает значение переменной окружения или значение по умолчанию.
// Параметры:
// key — имя переменной окружения или параметра для поиска.
// defaultValue — резервное значение, возвращаемое, если параметр не задан или пуст.
func GetEnvOrDefault(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// getBoolEnv разбирает логическое значение переменной окружения или возвращает значение по умолчанию.
// Параметры:
// key — имя переменной окружения или параметра для поиска.
// defaultValue — резервное значение, возвращаемое, если параметр не задан или пуст.
func getBoolEnv(key string, defaultValue bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	value = strings.ToLower(strings.TrimSpace(value))
	return value == "true" || value == "1" || value == "yes" || value == "on"
}

// GetBackgroundFetchEnabled сообщает, включена ли фоновая загрузка лент.
// Если переменная не задана или пуста, возвращает true.
func GetBackgroundFetchEnabled() bool {
	return getBoolEnv("GO_RSS_UI_BACKGROUND_FETCH_ENABLED", true)
}

// IsCypressMode сообщает, запущено ли приложение в режиме Cypress.
// Возвращает true, если переменная GO_RSS_UI_CYPRESS равна "true".
func IsCypressMode() bool {
	return getBoolEnv("GO_RSS_UI_CYPRESS", false)
}

// GetRedisHost возвращает адрес Redis из переменной окружения.
// По умолчанию возвращает "localhost".
func GetRedisHost() string {
	return GetEnvOrDefault("GO_RSS_UI_REDIS_HOST", "localhost")
}

// GetRedisPort возвращает порт Redis из переменной окружения.
// По умолчанию возвращает "6379".
func GetRedisPort() string {
	return GetEnvOrDefault("GO_RSS_UI_REDIS_PORT", "6379")
}

// GetRedisPassword возвращает пароль Redis из переменной окружения.
// По умолчанию возвращает пустую строку.
func GetRedisPassword() string {
	return os.Getenv("GO_RSS_UI_REDIS_PASSWORD")
}

// GetRedisOptions возвращает параметры подключения из GO_RSS_UI_REDIS_URL или отдельных настроек.
func GetRedisOptions() (*redis.Options, error) {
	if redisURL := os.Getenv("GO_RSS_UI_REDIS_URL"); redisURL != "" {
		return redis.ParseURL(redisURL)
	}
	return &redis.Options{
		Addr:     GetRedisAddr(),
		Password: GetRedisPassword(),
	}, nil
}

// GetRedisAddr возвращает адрес Redis в формате "host:port".
func GetRedisAddr() string {
	return fmt.Sprintf("%s:%s", GetRedisHost(), GetRedisPort())
}

// GetServerPort возвращает порт сервера из переменной окружения.
// Возвращает 8082, если переменная не задана или некорректна.
func GetServerPort() string {
	value := os.Getenv("GO_RSS_UI_PORT")
	if value == "" {
		return "8082"
	}
	// Проверить, что значение является допустимым номером порта.
	port, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || port <= 0 || port > 65535 {
		log.Printf("Warning: Invalid GO_RSS_UI_PORT value '%s', using default 8082", value)
		return "8082"
	}
	return value
}

// IsProduction возвращает true, если приложение работает в production-режиме.
func IsProduction() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv("GO_RSS_UI_ENV")), "production") ||
		strings.EqualFold(strings.TrimSpace(os.Getenv("GIN_MODE")), "release")
}

// GetSessionSecret возвращает настроенный секрет сессии.
// В production необходимо задать GO_RSS_UI_SESSION_SECRET длиной не менее 32 символов.
// Вне production при отсутствии переменной создаётся случайный временный секрет.
func GetSessionSecret() string {
	secret := strings.TrimSpace(os.Getenv("GO_RSS_UI_SESSION_SECRET"))
	if secret != "" {
		if len(secret) < 32 {
			log.Printf("Warning: GO_RSS_UI_SESSION_SECRET is shorter than 32 characters")
		}
		return secret
	}

	if IsProduction() {
		log.Fatal("GO_RSS_UI_SESSION_SECRET must be set in production and should be at least 32 characters long")
	}

	generatedSecret := make([]byte, 32)
	if _, err := rand.Read(generatedSecret); err != nil {
		log.Fatal("failed to generate development session secret: ", err)
	}

	log.Printf("Warning: GO_RSS_UI_SESSION_SECRET is not set; using an ephemeral development secret")
	return base64.StdEncoding.EncodeToString(generatedSecret)
}

// GetSessionSecure возвращает признак необходимости использовать защищённые cookie.
// В production защищённые cookie включены автоматически; настройку можно переопределить явно.
func GetSessionSecure() bool {
	if os.Getenv("GO_RSS_UI_SESSION_SECURE") != "" {
		return getBoolEnv("GO_RSS_UI_SESSION_SECURE", false)
	}

	return IsProduction()
}
