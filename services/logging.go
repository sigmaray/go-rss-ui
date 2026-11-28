// This file stores feed-fetch logs and activity counters in Redis and reads them for the UI.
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

// LogEntry represents a single log entry
// LogEntry records the result of one RSS feed fetch.
type LogEntry struct {
	Timestamp time.Time `json:"timestamp"`
	Type      string    `json:"type"` // "success" or "error"
	FeedURL   string    `json:"feed_url"`
	Message   string    `json:"message"`
}

// AddLogEntry adds a log entry to Redis storage
// Maintains maximum of 1000 entries by removing oldest entries
// AddLogEntry stores a feed-fetch result in Redis when Redis is available.
// Arguments:
// logType identifies whether the feed-fetch result is a success or an error.
// feedURL is the address of the RSS or Atom source to store or fetch.
// message is the human-readable status text to store or display.
func AddLogEntry(logType, feedURL, message string) {
	if app.RedisClient == nil {
		// If Redis is not available, skip logging
		return
	}

	entry := LogEntry{
		Timestamp: time.Now(),
		Type:      logType,
		FeedURL:   feedURL,
		Message:   message,
	}

	// Serialize to JSON
	entryJSON, err := json.Marshal(entry)
	if err != nil {
		// If serialization fails, log error but don't block
		app.Logger.Error().Err(err).Msg("Failed to serialize log entry")
		return
	}

	// Use pipeline for atomicity
	pipe := app.RedisClient.Pipeline()
	pipe.LPush(app.RedisCtx, fetchLogsRedisKey, string(entryJSON))
	pipe.LTrim(app.RedisCtx, fetchLogsRedisKey, 0, maxLogSize-1)
	_, _ = pipe.Exec(app.RedisCtx) // Ignore Redis errors to not block execution
}

// GetLogEntries returns all log entries from Redis
// GetLogEntries returns the most recent feed-fetch results from Redis.
func GetLogEntries() []LogEntry {
	var entries []LogEntry

	if app.RedisClient == nil {
		// If Redis is not available, return empty slice
		return entries
	}

	// Get logs from Redis (up to 1000 entries)
	logs, err := app.RedisClient.LRange(app.RedisCtx, fetchLogsRedisKey, 0, maxLogSize-1).Result()
	if err != nil {
		// If error occurs, log it but return empty slice
		app.Logger.Error().Err(err).Msg("Failed to get fetch logs from Redis")
		return entries
	}

	// Parse JSON logs
	// Redis LPUSH adds to the left, so LRANGE 0 999 returns newest first
	for _, logJSON := range logs {
		var entry LogEntry
		if err := json.Unmarshal([]byte(logJSON), &entry); err != nil {
			// If parsing fails, skip this entry
			app.Logger.Error().Err(err).Msg("Failed to parse fetch log entry")
			continue
		}
		entries = append(entries, entry)
	}

	return entries
}

// IncrementItemsCreatedStats increments the counter for items created in the current hour
// IncrementItemsCreatedStats updates hourly and daily item-creation counters.
func IncrementItemsCreatedStats() {
	if app.RedisClient == nil {
		return
	}

	// Get current hour in format: YYYY-MM-DD-HH
	now := time.Now()
	hourKey := fmt.Sprintf("%s:%s", itemsCreatedStatsKey, now.Format("2006-01-02-15"))

	// Increment counter for this hour
	app.RedisClient.Incr(app.RedisCtx, hourKey)

	// Set expiration to 48 hours (to keep data for 24 hours + buffer)
	app.RedisClient.Expire(app.RedisCtx, hourKey, 48*time.Hour)

	dayKey := fmt.Sprintf("%s:%s", itemsCreatedDailyStatsKey, now.Format("2006-01-02"))
	app.RedisClient.Incr(app.RedisCtx, dayKey)
	app.RedisClient.Expire(app.RedisCtx, dayKey, (itemsCreatedDailyDays+30)*24*time.Hour)
}

// GetItemsCreatedStats returns statistics for items created in the last 24 hours
// Returns a map where key is hour (format: "YYYY-MM-DD HH:00") and value is count
// GetItemsCreatedStats returns item-creation counts for each of the last 24 hours.
func GetItemsCreatedStats() map[string]int64 {
	stats := make(map[string]int64)

	if app.RedisClient == nil {
		return stats
	}

	// Get keys for last 24 hours
	now := time.Now()
	for i := 0; i < 24; i++ {
		hourTime := now.Add(-time.Duration(i) * time.Hour)
		hourKey := fmt.Sprintf("%s:%s", itemsCreatedStatsKey, hourTime.Format("2006-01-02-15"))

		// Get count for this hour
		count, err := app.RedisClient.Get(app.RedisCtx, hourKey).Int64()
		if err == nil {
			// Format hour for display: "YYYY-MM-DD HH:00"
			displayKey := hourTime.Format("2006-01-02 15:00")
			stats[displayKey] = count
		}
	}

	return stats
}

// GetItemsCreatedDailyStats returns statistics for items created in the last 30 days.
// Returns a map where key is day (format: "YYYY-MM-DD") and value is count.
// GetItemsCreatedDailyStats returns item-creation counts for the last 30 days.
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

// GetItemsCreatedDailyChartData returns labels and counts for the daily items chart (last 30 days).
// GetItemsCreatedDailyChartData returns date labels and counts for the daily chart.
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

// IncrementFeedFetchStats increments the counter for successful or failed feed fetches in the current hour
// IncrementFeedFetchStats increments the hourly success or error counter.
// Arguments:
// success indicates whether the fetch succeeded, selecting the corresponding counter.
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

// GetFeedFetchStats returns successful and failed feed fetch counts for the last 24 hours.
// Map keys use format "YYYY-MM-DD HH:00".
// GetFeedFetchStats returns hourly successful and failed fetch counts for 24 hours.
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
