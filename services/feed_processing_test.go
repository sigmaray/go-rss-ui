// This file tests feed filtering, scheduling, and fetch failure handling.
package services

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
	"go-rss-ui/app"
	"go-rss-ui/database"
	"go-rss-ui/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// setupFeedProcessingTest prepares an isolated SQLite database and logger.
// Arguments:
// t provides test cleanup hooks, assertions, and failure reporting.
func setupFeedProcessingTest(t *testing.T) {
	t.Helper()
	previousDB := database.DB
	previousLogger := app.Logger
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&models.Feed{}, &models.Item{}, &models.AppSettings{}))
	database.DB = db
	logger := zerolog.New(os.Stderr)
	app.Logger = &logger
	t.Cleanup(func() {
		database.DB = previousDB
		app.Logger = previousLogger
		sqlDB, err := db.DB()
		if err == nil {
			_ = sqlDB.Close()
		}
	})
}

// TestProcessFeedsWithFilterExcludesTestFeeds checks feed filtering and item persistence.
// Arguments:
// t provides test cleanup hooks, assertions, and failure reporting.
func TestProcessFeedsWithFilterExcludesTestFeeds(t *testing.T) {
	setupFeedProcessingTest(t)
	feedServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml")
		_, _ = w.Write([]byte(`<rss version="2.0"><channel><title>Feed</title><description>Test</description><link>https://example.com</link><item><title>Entry</title><link>https://example.com/1</link><guid>entry-1</guid></item></channel></rss>`))
	}))
	defer feedServer.Close()

	require.NoError(t, database.DB.Create(&models.Feed{URL: feedServer.URL, Active: true}).Error)
	require.NoError(t, database.DB.Create(&models.Feed{URL: feedServer.URL + "/test_feeds/sample.xml", Active: true}).Error)
	inactiveFeed := models.Feed{URL: feedServer.URL + "/inactive", Active: true}
	require.NoError(t, database.DB.Create(&inactiveFeed).Error)
	require.NoError(t, database.DB.Model(&inactiveFeed).Update("active", false).Error)

	created, updated, failures := ProcessFeedsWithFilter(false)
	require.Equal(t, 1, created)
	require.Zero(t, updated)
	require.Zero(t, failures)
	var items []models.Item
	require.NoError(t, database.DB.Find(&items).Error)
	require.Len(t, items, 1)
}

// TestProcessDueFeedsUsesPerFeedSchedule verifies due, recent, and failed feeds are scheduled correctly.
// Arguments:
// t provides test cleanup hooks, assertions, and failure reporting.
func TestProcessDueFeedsUsesPerFeedSchedule(t *testing.T) {
	setupFeedProcessingTest(t)
	feedServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml")
		_, _ = w.Write([]byte(`<rss version="2.0"><channel><title>Feed</title><description>Test</description><link>https://example.com</link><item><title>Entry</title><link>https://example.com/1</link><guid>entry-1</guid></item></channel></rss>`))
	}))
	defer feedServer.Close()

	now := time.Now()
	recent := now.Add(-10 * time.Second)
	shortInterval := 5
	recentInterval := 60
	require.NoError(t, database.DB.Create(&models.AppSettings{ID: 1, FeedFetchIntervalSeconds: 60}).Error)
	recentFeeds := make([]models.Feed, feedProcessingBatchSize)
	for i := range recentFeeds {
		recentFeeds[i] = models.Feed{
			URL:                       fmt.Sprintf("%s/recent/%d", feedServer.URL, i),
			Active:                    true,
			CheckIntervalSeconds:      &recentInterval,
			LastSuccessfullyFetchedAt: &recent,
		}
	}
	require.NoError(t, database.DB.CreateInBatches(&recentFeeds, 50).Error)
	require.NoError(t, database.DB.Create(&models.Feed{URL: feedServer.URL + "/short", Active: true, CheckIntervalSeconds: &shortInterval, LastSuccessfullyFetchedAt: &recent}).Error)

	created, updated, failures := ProcessDueFeeds(false)
	require.Equal(t, 1, created)
	require.Zero(t, updated)
	require.Zero(t, failures)
	var items []models.Item
	require.NoError(t, database.DB.Find(&items).Error)
	require.Len(t, items, 1)
}

// TestProcessDueFeedsRecordsFetchFailure checks that a failed HTTP fetch is persisted for the next schedule.
// Arguments:
// t provides test cleanup hooks, assertions, and failure reporting.
func TestProcessDueFeedsRecordsFetchFailure(t *testing.T) {
	setupFeedProcessingTest(t)
	feedServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	defer feedServer.Close()
	require.NoError(t, database.DB.Create(&models.Feed{URL: feedServer.URL, Active: true}).Error)

	created, updated, failures := ProcessDueFeeds(false)
	require.Zero(t, created)
	require.Zero(t, updated)
	require.Equal(t, 1, failures)
	var feed models.Feed
	require.NoError(t, database.DB.First(&feed).Error)
	require.NotEmpty(t, feed.LastError)
	require.NotNil(t, feed.LastErrorAt)
}
