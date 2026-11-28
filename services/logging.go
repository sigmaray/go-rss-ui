// Этот файл сохраняет в Redis журналы загрузки лент и счётчики активности и предоставляет их интерфейсу.
package services

import (
	"encoding/json"
	"fmt"
	"time"

	"go-rss-ui/app"
)

const (
	fetchLogsRedisKey         = "app:fetch-logs"
	itemsCreatedStatsKey      = "app:items:created:stats"
	itemsCreatedDailyStatsKey = "app:items:created:daily:stats"
	feedFetchSuccessStatsKey  = "app:feeds:fetch:success:stats"
	feedFetchErrorStatsKey    = "app:feeds:fetch:error:stats"
	maxLogSize                = 1000
	itemsCreatedDailyDays     = 30
)

// LogEntry представляет одну запись журнала.
// LogEntry содержит результат одной загрузки RSS-ленты.
type LogEntry struct {
	Timestamp time.Time `json:"timestamp"`
	Type      string    `json:"type"` // "success" or "error"
	FeedURL   string    `json:"feed_url"`
	Message   string    `json:"message"`
}

// AddLogEntry добавляет запись журнала в хранилище Redis.
// Ограничивает число записей до 1000, удаляя самые старые.
// AddLogEntry сохраняет результат загрузки ленты в Redis, если Redis доступен.
// Параметры:
// logType указывает, завершилась ли загрузка ленты успешно или с ошибкой.
// feedURL — адрес источника RSS или Atom для сохранения или загрузки.
// message — понятный пользователю текст состояния для сохранения или отображения.
func AddLogEntry(logType, feedURL, message string) {
	if app.RedisClient == nil {
		// Если Redis недоступен, пропустить запись журнала.
		return
	}

	entry := LogEntry{
		Timestamp: time.Now(),
		Type:      logType,
		FeedURL:   feedURL,
		Message:   message,
	}

	// Сериализовать в JSON.
	entryJSON, err := json.Marshal(entry)
	if err != nil {
		// Если сериализация завершилась ошибкой, записать её в журнал и продолжить.
		app.Logger.Error().Err(err).Msg("Failed to serialize log entry")
		return
	}

	// Использовать конвейер для атомарности операций.
	pipe := app.RedisClient.Pipeline()
	pipe.LPush(app.RedisCtx, fetchLogsRedisKey, string(entryJSON))
	pipe.LTrim(app.RedisCtx, fetchLogsRedisKey, 0, maxLogSize-1)
	_, _ = pipe.Exec(app.RedisCtx) // Ignore Redis errors to not block execution
}

// GetLogEntries возвращает все записи журнала из Redis.
// GetLogEntries возвращает из Redis последние результаты загрузки лент.
func GetLogEntries() []LogEntry {
	var entries []LogEntry

	if app.RedisClient == nil {
		// Если Redis недоступен, вернуть пустой список.
		return entries
	}

	// Получить из Redis до 1000 записей журнала.
	logs, err := app.RedisClient.LRange(app.RedisCtx, fetchLogsRedisKey, 0, maxLogSize-1).Result()
	if err != nil {
		// При ошибке записать её в журнал, но вернуть пустой список.
		app.Logger.Error().Err(err).Msg("Failed to get fetch logs from Redis")
		return entries
	}

	// Разобрать журналы JSON.
	// Redis LPUSH добавляет в начало, поэтому LRANGE 0 999 возвращает сначала новые записи.
	for _, logJSON := range logs {
		var entry LogEntry
		if err := json.Unmarshal([]byte(logJSON), &entry); err != nil {
			// Если разбор не удался, пропустить запись.
			app.Logger.Error().Err(err).Msg("Failed to parse fetch log entry")
			continue
		}
		entries = append(entries, entry)
	}

	return entries
}

// IncrementItemsCreatedStats увеличивает счётчик записей, созданных за текущий час.
// IncrementItemsCreatedStats обновляет почасовые и дневные счётчики создания записей.
func IncrementItemsCreatedStats() {
	if app.RedisClient == nil {
		return
	}

	// Получить текущий час в формате YYYY-MM-DD-HH.
	now := time.Now()
	hourKey := fmt.Sprintf("%s:%s", itemsCreatedStatsKey, now.Format("2006-01-02-15"))

	// Увеличить счётчик за этот час.
	app.RedisClient.Incr(app.RedisCtx, hourKey)

	// Установить срок хранения 48 часов (сутки плюс запас).
	app.RedisClient.Expire(app.RedisCtx, hourKey, 48*time.Hour)

	dayKey := fmt.Sprintf("%s:%s", itemsCreatedDailyStatsKey, now.Format("2006-01-02"))
	app.RedisClient.Incr(app.RedisCtx, dayKey)
	app.RedisClient.Expire(app.RedisCtx, dayKey, (itemsCreatedDailyDays+30)*24*time.Hour)
}

// GetItemsCreatedStats возвращает статистику записей, созданных за последние 24 часа.
// Возвращает карту, где ключ — час в формате "YYYY-MM-DD HH:00", а значение — число записей.
// GetItemsCreatedStats возвращает число созданных записей для каждого из последних 24 часов.
func GetItemsCreatedStats() map[string]int64 {
	stats := make(map[string]int64)

	if app.RedisClient == nil {
		return stats
	}

	// Получить ключи за последние 24 часа.
	now := time.Now()
	for i := 0; i < 24; i++ {
		hourTime := now.Add(-time.Duration(i) * time.Hour)
		hourKey := fmt.Sprintf("%s:%s", itemsCreatedStatsKey, hourTime.Format("2006-01-02-15"))

		// Получить число записей за этот час.
		count, err := app.RedisClient.Get(app.RedisCtx, hourKey).Int64()
		if err == nil {
			// Отформатировать час для отображения: "YYYY-MM-DD HH:00".
			displayKey := hourTime.Format("2006-01-02 15:00")
			stats[displayKey] = count
		}
	}

	return stats
}

// GetItemsCreatedDailyStats возвращает статистику записей, созданных за последние 30 дней.
// Возвращает карту, где ключ — день в формате "YYYY-MM-DD", а значение — число записей.
// GetItemsCreatedDailyStats возвращает число созданных записей за последние 30 дней.
func GetItemsCreatedDailyStats() map[string]int64 {
	stats := make(map[string]int64)

	if app.RedisClient == nil {
		return stats
	}

	now := time.Now()
	for i := 0; i < itemsCreatedDailyDays; i++ {
		dayTime := now.AddDate(0, 0, -i)
		dayKey := fmt.Sprintf("%s:%s", itemsCreatedDailyStatsKey, dayTime.Format("2006-01-02"))

		count, err := app.RedisClient.Get(app.RedisCtx, dayKey).Int64()
		if err == nil {
			stats[dayTime.Format("2006-01-02")] = count
		}
	}

	return stats
}

// GetItemsCreatedDailyChartData возвращает подписи и значения дневного графика записей за последние 30 дней.
// GetItemsCreatedDailyChartData возвращает подписи дат и значения дневного графика.
func GetItemsCreatedDailyChartData() (labels []string, data []int64) {
	stats := GetItemsCreatedDailyStats()
	now := time.Now()
	labels = make([]string, itemsCreatedDailyDays)
	data = make([]int64, itemsCreatedDailyDays)

	for i := 0; i < itemsCreatedDailyDays; i++ {
		dayTime := now.AddDate(0, 0, -(itemsCreatedDailyDays - 1 - i))
		dayLabel := dayTime.Format("2006-01-02")
		labels[i] = dayLabel
		if count, ok := stats[dayLabel]; ok {
			data[i] = count
		}
	}

	return labels, data
}

// IncrementFeedFetchStats увеличивает счётчик успешных или неудачных загрузок лент за текущий час.
// IncrementFeedFetchStats увеличивает почасовой счётчик успешных загрузок или ошибок.
// Параметры:
// success указывает, прошла ли загрузка успешно, и определяет используемый счётчик.
func IncrementFeedFetchStats(success bool) {
	if app.RedisClient == nil {
		return
	}

	now := time.Now()
	baseKey := feedFetchErrorStatsKey
	if success {
		baseKey = feedFetchSuccessStatsKey
	}
	hourKey := fmt.Sprintf("%s:%s", baseKey, now.Format("2006-01-02-15"))

	app.RedisClient.Incr(app.RedisCtx, hourKey)
	app.RedisClient.Expire(app.RedisCtx, hourKey, 48*time.Hour)
}

// GetFeedFetchStats возвращает число успешных и неудачных загрузок лент за последние 24 часа.
// Ключи карты имеют формат "YYYY-MM-DD HH:00".
// GetFeedFetchStats возвращает почасовое число успешных и неудачных загрузок за сутки.
func GetFeedFetchStats() (successStats, errorStats map[string]int64) {
	successStats = make(map[string]int64)
	errorStats = make(map[string]int64)

	if app.RedisClient == nil {
		return successStats, errorStats
	}

	now := time.Now()
	for i := 0; i < 24; i++ {
		hourTime := now.Add(-time.Duration(i) * time.Hour)
		hourSuffix := hourTime.Format("2006-01-02-15")
		displayKey := hourTime.Format("2006-01-02 15:00")

		if count, err := app.RedisClient.Get(app.RedisCtx, fmt.Sprintf("%s:%s", feedFetchSuccessStatsKey, hourSuffix)).Int64(); err == nil {
			successStats[displayKey] = count
		}
		if count, err := app.RedisClient.Get(app.RedisCtx, fmt.Sprintf("%s:%s", feedFetchErrorStatsKey, hourSuffix)).Int64(); err == nil {
			errorStats[displayKey] = count
		}
	}

	return successStats, errorStats
}
