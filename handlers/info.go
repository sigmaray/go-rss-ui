// Этот файл отображает сведения о работе приложения для администратора и обрабатывает выгрузку схемы БД.
package handlers

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"go-rss-ui/config"
	"go-rss-ui/database"
	"go-rss-ui/models"
	"go-rss-ui/services"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

// EnvVarInfo содержит сведения о переменной окружения.
// EnvVarInfo описывает параметр окружения на странице сведений о приложении.
type EnvVarInfo struct {
	Name        string
	Value       string
	Description string
}

// ShowInfo отображает настройки приложения и сведения о его работе для администратора.
func ShowInfo(c *gin.Context) {
	// Получить статистику.
	var feedsCount int64
	database.DB.Model(&models.Feed{}).Count(&feedsCount)

	var itemsCount int64
	database.DB.Model(&models.Item{}).Count(&itemsCount)

	// Получить время последней успешной загрузки.
	var lastSuccessFeed models.Feed
	var lastSuccessTime *time.Time
	database.DB.Where("last_successfully_fetched_at IS NOT NULL").
		Order("last_successfully_fetched_at DESC").
		First(&lastSuccessFeed)
	if lastSuccessFeed.LastSuccessfullyFetchedAt != nil {
		lastSuccessTime = lastSuccessFeed.LastSuccessfullyFetchedAt
	}

	// Получить время последней ошибки загрузки.
	var lastErrorFeed models.Feed
	var lastErrorTime *time.Time
	var lastError string
	database.DB.Where("last_error_at IS NOT NULL").
		Order("last_error_at DESC").
		First(&lastErrorFeed)
	if lastErrorFeed.LastErrorAt != nil {
		lastErrorTime = lastErrorFeed.LastErrorAt
		lastError = lastErrorFeed.LastError
	}

	// Получить переменные окружения.
	envVars := []EnvVarInfo{
		{
			Name:        "GO_RSS_UI_DATABASE_URL",
			Value:       maskPassword(os.Getenv("GO_RSS_UI_DATABASE_URL")),
			Description: "Complete PostgreSQL connection string (takes precedence over individual GO_RSS_UI_DB_* variables). Example: host=localhost user=postgres password=secret dbname=go_rss_ui port=5432 sslmode=disable TimeZone=UTC",
		},
		{
			Name:        "GO_RSS_UI_DB_HOST",
			Value:       config.GetEnvOrDefault("GO_RSS_UI_DB_HOST", "localhost (default)"),
			Description: "PostgreSQL database host",
		},
		{
			Name:        "GO_RSS_UI_DB_USER",
			Value:       config.GetEnvOrDefault("GO_RSS_UI_DB_USER", "postgres (default)"),
			Description: "PostgreSQL database user",
		},
		{
			Name:        "GO_RSS_UI_DB_PASSWORD",
			Value:       maskPassword(config.GetEnvOrDefault("GO_RSS_UI_DB_PASSWORD", "postgres (default)")),
			Description: "PostgreSQL database password",
		},
		{
			Name:        "GO_RSS_UI_DB_NAME",
			Value:       config.GetEnvOrDefault("GO_RSS_UI_DB_NAME", "go_rss_ui (default)"),
			Description: "PostgreSQL database name",
		},
		{
			Name:        "GO_RSS_UI_DB_PORT",
			Value:       config.GetEnvOrDefault("GO_RSS_UI_DB_PORT", "5432 (default)"),
			Description: "PostgreSQL database port",
		},
		{
			Name:        "GO_RSS_UI_DB_SSLMODE",
			Value:       config.GetEnvOrDefault("GO_RSS_UI_DB_SSLMODE", "disable (default)"),
			Description: "PostgreSQL SSL mode",
		},
		{
			Name:        "GO_RSS_UI_DB_TIMEZONE",
			Value:       config.GetEnvOrDefault("GO_RSS_UI_DB_TIMEZONE", "Asia/Shanghai (default)"),
			Description: "PostgreSQL timezone",
		},
		{
			Name:        "GO_RSS_UI_BACKGROUND_FETCH_ENABLED",
			Value:       getEnvValueOrDefault("GO_RSS_UI_BACKGROUND_FETCH_ENABLED", "true (default)"),
			Description: "Enable/disable background feed fetching",
		},
		{
			Name:        "GO_RSS_UI_CYPRESS",
			Value:       getEnvValueOrDefault("GO_RSS_UI_CYPRESS", "false (default)"),
			Description: "Enable Cypress mode (enables /tools page for testing)",
		},
		{
			Name:        "GO_RSS_UI_PORT",
			Value:       config.GetEnvOrDefault("GO_RSS_UI_PORT", "8082 (default)"),
			Description: "Server port",
		},
		{
			Name:        "GO_RSS_UI_REDIS_URL",
			Value:       maskPassword(os.Getenv("GO_RSS_UI_REDIS_URL")),
			Description: "Complete Redis connection string (takes precedence over individual GO_RSS_UI_REDIS_* variables). Example: redis://:secret@localhost:6379/0",
		},
		{
			Name:        "GO_RSS_UI_REDIS_HOST",
			Value:       config.GetEnvOrDefault("GO_RSS_UI_REDIS_HOST", "localhost (default)"),
			Description: "Redis host",
		},
		{
			Name:        "GO_RSS_UI_REDIS_PORT",
			Value:       config.GetEnvOrDefault("GO_RSS_UI_REDIS_PORT", "6379 (default)"),
			Description: "Redis port",
		},
		{
			Name:        "GO_RSS_UI_REDIS_PASSWORD",
			Value:       maskPassword(config.GetEnvOrDefault("GO_RSS_UI_REDIS_PASSWORD", "(empty)")),
			Description: "Redis password",
		},
	}

	data := getTemplateData(c, gin.H{
		"title":           "System Information",
		"feedsCount":      feedsCount,
		"itemsCount":      itemsCount,
		"lastSuccessTime": lastSuccessTime,
		"lastSuccessFeed": lastSuccessFeed,
		"lastErrorTime":   lastErrorTime,
		"lastError":       lastError,
		"lastErrorFeed":   lastErrorFeed,
		"envVars":         envVars,
	})
	c.HTML(http.StatusOK, "info.html", data)
}

// DumpDBStructureAdmin создаёт и передаёт администратору выгрузку схемы базы данных.
func DumpDBStructureAdmin(c *gin.Context) {
	session := sessions.Default(c)

	err := services.DumpDBStructure()
	if err != nil {
		addFlashError(session, "Failed to dump database structure: "+err.Error())
		saveSession(session)
		c.Redirect(http.StatusFound, "/admin/info")
		return
	}

	addFlashSuccess(session, "Database structure dumped successfully to structure.sql")
	saveSession(session)
	c.Redirect(http.StatusFound, "/admin/info")
}

// maskPassword скрывает учётные данные в строке подключения к базе данных или Redis.
// Параметры:
// value — строка подключения, пароль в которой нужно скрыть перед отображением.
func maskPassword(value string) string {
	if value == "" {
		return "(not set)"
	}
	if strings.HasPrefix(value, "redis://") || strings.HasPrefix(value, "rediss://") {
		parsed, err := url.Parse(value)
		if err != nil {
			return "(invalid Redis URL)"
		}
		if parsed.User != nil {
			if _, hasPassword := parsed.User.Password(); hasPassword {
				username := parsed.User.Username()
				parsed.User = url.UserPassword(username, "***")
				return parsed.String()
			}
		}
	}
	// Handle postgres://user:password@host format
	if strings.HasPrefix(value, "postgres://") || strings.HasPrefix(value, "postgresql://") {
		parts := strings.Split(value, "@")
		if len(parts) == 2 {
			authPart := parts[0]
			if strings.Contains(authPart, ":") {
				authParts := strings.Split(authPart, ":")
				if len(authParts) >= 3 {
					// postgres://user:password@host
					return fmt.Sprintf("%s:%s:***@%s", authParts[0], authParts[1], parts[1])
				}
			}
		}
	}
	// Если строка подключения содержит password=, скрыть пароль.
	if strings.Contains(value, "password=") {
		parts := strings.Split(value, " ")
		for i, part := range parts {
			if strings.HasPrefix(part, "password=") {
				parts[i] = "password=***"
				break
			}
		}
		return strings.Join(parts, " ")
	}
	// Иначе скрыть всё значение, если оно похоже на пароль.
	if len(value) > 0 && value != "(not set)" {
		return "***"
	}
	return value
}

// getEnvValueOrDefault возвращает значение или строку по умолчанию.
// getEnvValueOrDefault возвращает значение переменной окружения или настроенное резервное значение.
// Параметры:
// key — имя переменной окружения или параметра для поиска.
// defaultValue — резервное значение, возвращаемое, если параметр не задан или пуст.
func getEnvValueOrDefault(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
