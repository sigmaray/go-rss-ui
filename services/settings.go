// This file reads and updates feed-fetch settings and signals schedule changes to the background worker.
package services

import (
	"fmt"

	"go-rss-ui/app"
	"go-rss-ui/database"
	"go-rss-ui/models"
)

const (
	DefaultFeedFetchIntervalSeconds = 60
	maxFeedFetchIntervalSeconds     = 2_147_483_647
)

var feedScheduleUpdates = make(chan struct{}, 1)

// GetFeedFetchIntervalSeconds returns the global feed-fetch interval setting.
func GetFeedFetchIntervalSeconds() int {
	ensurePrimaryDatabase()

	var settings models.AppSettings
	if err := database.DB.First(&settings, 1).Error; err != nil {
		app.Logger.Error().Err(err).Msg("Failed to load app settings; using default feed fetch interval")
		return DefaultFeedFetchIntervalSeconds
	}
	if settings.FeedFetchIntervalSeconds < 1 {
		return DefaultFeedFetchIntervalSeconds
	}
	return settings.FeedFetchIntervalSeconds
}

// FeedScheduleUpdates returns the channel signaled when the fetch schedule changes.
func FeedScheduleUpdates() <-chan struct{} {
	return feedScheduleUpdates
}

// NotifyFeedScheduleChanged signals the background worker to reload its schedule.
func NotifyFeedScheduleChanged() {
	select {
	case feedScheduleUpdates <- struct{}{}:
	default:
	}
}

// UpdateFeedFetchIntervalSeconds validates and stores the global fetch interval.
// Arguments:
// seconds is the requested global feed-fetch interval in seconds.
func UpdateFeedFetchIntervalSeconds(seconds int) error {
	if seconds < 1 || seconds > maxFeedFetchIntervalSeconds {
		return fmt.Errorf("feed fetch interval must be between 1 and %d seconds", maxFeedFetchIntervalSeconds)
	}

	ensurePrimaryDatabase()
	result := database.DB.Model(&models.AppSettings{}).
		Where("id = ?", 1).
		Update("feed_fetch_interval_seconds", seconds)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		settings := models.AppSettings{ID: 1, FeedFetchIntervalSeconds: seconds}
		if err := database.DB.Create(&settings).Error; err != nil {
			return err
		}
	}
	NotifyFeedScheduleChanged()
	return nil
}
