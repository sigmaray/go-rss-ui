// This file fetches RSS feeds, stores or updates their entries, and runs the background fetch worker.
package services

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/mmcdole/gofeed"
	"go-rss-ui/app"
	"go-rss-ui/database"
	"go-rss-ui/models"
	"go-rss-ui/validation"
	"gorm.io/gorm"
)

const feedProcessingBatchSize = 100

// ProcessAllFeeds fetches all active feeds and returns item and error counts.
func ProcessAllFeeds() (itemsCreated, itemsUpdated, errorsCount int) {
	itemsCreated, itemsUpdated, errorsCount, _ = ProcessAllFeedsWithCount()
	return itemsCreated, itemsUpdated, errorsCount
}

// ProcessAllFeedsWithCount fetches active feeds and returns the number selected for processing.
func ProcessAllFeedsWithCount() (itemsCreated, itemsUpdated, errorsCount, feedsCount int) {
	return processFeedsWithFilterAndCount(true)
}

// ProcessFeedsWithFilter fetches active feeds, optionally including test feeds.
// Arguments:
// includeTest controls whether test feeds are included in feed processing.
func ProcessFeedsWithFilter(includeTest bool) (itemsCreated, itemsUpdated, errorsCount int) {
	itemsCreated, itemsUpdated, errorsCount, _ = processFeedsWithFilterAndCount(includeTest)
	return itemsCreated, itemsUpdated, errorsCount
}

// processFeedsWithFilterAndCount processes active feeds in bounded batches and reports how many were selected.
// Arguments:
// includeTest controls whether test feeds are included in feed processing.
func processFeedsWithFilterAndCount(includeTest bool) (itemsCreated, itemsUpdated, errorsCount, feedsCount int) {
	ensurePrimaryDatabase()

	query := database.DB.Where("active = ?", true)
	if !includeTest {
		query = query.Where("url NOT LIKE ?", "%/test_feeds/%")
	}
	var feeds []models.Feed
	err := query.FindInBatches(&feeds, feedProcessingBatchSize, func(_ *gorm.DB, _ int) error {
		feedsCount += len(feeds)
		created, updated, failures := processFeeds(feeds)
		itemsCreated += created
		itemsUpdated += updated
		errorsCount += failures
		return nil
	}).Error
	if err != nil {
		app.Logger.Error().Err(err).Msg("Failed to load feeds for fetch")
		errorsCount++
	}
	return itemsCreated, itemsUpdated, errorsCount, feedsCount
}

// ProcessDueFeeds fetches feeds whose configured next-fetch time has arrived.
// Arguments:
// includeTest controls whether test feeds are included in feed processing.
func ProcessDueFeeds(includeTest bool) (itemsCreated, itemsUpdated, errorsCount int) {
	ensurePrimaryDatabase()

	query := database.DB.Where("active = ?", true)
	if !includeTest {
		query = query.Where("url NOT LIKE ?", "%/test_feeds/%")
	}
	now := time.Now()
	globalInterval := GetFeedFetchIntervalSeconds()
	var feeds []models.Feed
	err := query.FindInBatches(&feeds, feedProcessingBatchSize, func(_ *gorm.DB, _ int) error {
		dueFeeds := make([]models.Feed, 0, len(feeds))
		for _, feed := range feeds {
			lastAttempt := feed.LastSuccessfullyFetchedAt
			if feed.LastErrorAt != nil && (lastAttempt == nil || feed.LastErrorAt.After(*lastAttempt)) {
				lastAttempt = feed.LastErrorAt
			}
			if lastAttempt == nil || now.Sub(*lastAttempt) >= time.Duration(feedCheckIntervalSeconds(feed, globalInterval))*time.Second {
				dueFeeds = append(dueFeeds, feed)
			}
		}
		created, updated, failures := processFeeds(dueFeeds)
		itemsCreated += created
		itemsUpdated += updated
		errorsCount += failures
		return nil
	}).Error
	if err != nil {
		app.Logger.Error().Err(err).Msg("Failed to load feeds for scheduled fetch")
		errorsCount++
	}
	return itemsCreated, itemsUpdated, errorsCount
}

// processFeeds fetches the supplied feeds concurrently and totals their results.
// Arguments:
// feeds contains the feed records to process in this operation.
func processFeeds(feeds []models.Feed) (itemsCreated, itemsUpdated, errorsCount int) {
	if len(feeds) == 0 {
		return 0, 0, 0
	}

	const maxWorkers = 10

	var mu sync.Mutex
	feedChan := make(chan models.Feed, len(feeds))
	var wg sync.WaitGroup

	for i := 0; i < maxWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			for feed := range feedChan {
				created, updated, feedErrors, _ := processFeed(feed)

				mu.Lock()
				itemsCreated += created
				itemsUpdated += updated
				errorsCount += feedErrors
				mu.Unlock()
			}
		}()
	}

	for _, feed := range feeds {
		feedChan <- feed
	}
	close(feedChan)

	wg.Wait()

	return itemsCreated, itemsUpdated, errorsCount
}

// NextFeedFetchIntervalSeconds returns the shortest active feed interval.
func NextFeedFetchIntervalSeconds() int {
	globalInterval := GetFeedFetchIntervalSeconds()

	var feeds []models.Feed
	if err := database.DB.Select("check_interval_seconds").Where("active = ?", true).Find(&feeds).Error; err != nil {
		app.Logger.Error().Err(err).Msg("Failed to load per-feed intervals; using global fetch interval")
		return globalInterval
	}

	interval := globalInterval
	for _, feed := range feeds {
		if feed.CheckIntervalSeconds != nil && *feed.CheckIntervalSeconds >= 1 && *feed.CheckIntervalSeconds <= models.MaxFeedCheckIntervalSeconds && *feed.CheckIntervalSeconds < interval {
			interval = *feed.CheckIntervalSeconds
		}
	}
	return interval
}

// feedCheckIntervalSeconds selects a feed-specific interval or the global default.
// Arguments:
// feed is the record whose per-feed interval is checked before scheduling a fetch.
// globalInterval is the application-wide fetch interval used when a feed has no override.
func feedCheckIntervalSeconds(feed models.Feed, globalInterval int) int {
	if feed.CheckIntervalSeconds == nil || *feed.CheckIntervalSeconds < 1 || *feed.CheckIntervalSeconds > models.MaxFeedCheckIntervalSeconds {
		return globalInterval
	}
	return *feed.CheckIntervalSeconds
}

// ProcessSingleFeed fetches one feed by ID and reports its item counts.
// Arguments:
// feedID identifies the feed whose entries should be fetched immediately.
func ProcessSingleFeed(feedID uint) (itemsCreated, itemsUpdated int, err error) {
	ensurePrimaryDatabase()

	var feed models.Feed
	if err := database.DB.First(&feed, feedID).Error; err != nil {
		return 0, 0, err
	}
	if !feed.Active {
		return 0, 0, errors.New("feed is inactive")
	}

	itemsCreated, itemsUpdated, _, err = processFeed(feed)
	return itemsCreated, itemsUpdated, err
}

// StartBackgroundFeedFetcher runs the periodic worker that processes due feeds.
func StartBackgroundFeedFetcher() {
	app.Logger.Info().Msg("Starting background feed fetcher")
	itemsCreated, itemsUpdated, errorsCount := ProcessAllFeeds()
	app.Logger.Info().
		Int("items_created", itemsCreated).
		Int("items_updated", itemsUpdated).
		Int("errors", errorsCount).
		Msg("Initial feed fetch completed")

	intervalUpdates := FeedScheduleUpdates()
	for {
		interval := NextFeedFetchIntervalSeconds()
		timer := time.NewTimer(time.Duration(interval) * time.Second)
		select {
		case <-timer.C:
		case <-intervalUpdates:
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			continue
		}
		app.Logger.Info().Msg("Background feed fetch started")
		itemsCreated, itemsUpdated, errorsCount = ProcessDueFeeds(true)
		app.Logger.Info().
			Int("items_created", itemsCreated).
			Int("items_updated", itemsUpdated).
			Int("errors", errorsCount).
			Msg("Background feed fetch completed")
	}
}

// processFeed downloads, parses, and stores entries from one feed.
// Arguments:
// feed is the source record whose URL is fetched and whose status is updated.
func processFeed(feed models.Feed) (itemsCreated, itemsUpdated, errorsCount int, err error) {
	parsedFeed, err := gofeed.NewParser().ParseURL(feed.URL)
	if err != nil {
		recordFeedFetchError(&feed, err)
		return 0, 0, 1, err
	}

	itemsCreated, itemsUpdated, errorsCount = processParsedFeed(&feed, parsedFeed)
	IncrementFeedFetchStats(true)
	return itemsCreated, itemsUpdated, errorsCount, nil
}

// processParsedFeed stores parsed entries and updates the feed's fetch metadata.
// Arguments:
// feed is the source record to update with metadata and entries from parsedFeed.
// parsedFeed contains the feed metadata and entries that should be persisted.
func processParsedFeed(feed *models.Feed, parsedFeed *gofeed.Feed) (itemsCreated, itemsUpdated, errorsCount int) {
	if err := updateFeedAfterSuccess(feed, parsedFeed); err != nil {
		app.Logger.Error().Err(err).Str("feed_url", feed.URL).Msg("Error saving feed metadata")
		errorsCount++
	}

	for _, item := range parsedFeed.Items {
		created, updated, err := upsertFeedItem(feed.ID, item)
		if err != nil {
			app.Logger.Error().Err(err).Str("feed_url", feed.URL).Msg("Error processing item")
			errorsCount++
			continue
		}

		if created {
			itemsCreated++
			IncrementItemsCreatedStats()
		}
		if updated {
			itemsUpdated++
		}
	}

	AddLogEntry(
		"success",
		feed.URL,
		fmt.Sprintf("Successfully fetched feed: %d created, %d updated", itemsCreated, itemsUpdated),
	)

	return itemsCreated, itemsUpdated, errorsCount
}

// updateFeedAfterSuccess saves the successful fetch time and feed metadata.
// Arguments:
// feed is the source record whose title, description, and successful-fetch time are updated.
// parsedFeed supplies the title and description saved to feed.
func updateFeedAfterSuccess(feed *models.Feed, parsedFeed *gofeed.Feed) error {
	if parsedFeed.Title != "" {
		feed.Title = parsedFeed.Title
	}
	if parsedFeed.Description != "" {
		feed.Description = parsedFeed.Description
	}

	now := time.Now()
	feed.LastSuccessfullyFetchedAt = &now
	feed.LastError = ""
	feed.LastErrorAt = nil

	return database.DB.Save(feed).Error
}

// recordFeedFetchError records a failed fetch and updates the feed's error status.
// Arguments:
// feed is the source record whose failed-fetch status and error message are saved.
// err is the error returned by the failed feed-fetch or parse operation.
func recordFeedFetchError(feed *models.Feed, err error) {
	IncrementFeedFetchStats(false)

	app.Logger.Error().Str("feed_url", feed.URL).Err(err).Msg("Error parsing feed")

	now := time.Now()
	feed.LastError = err.Error()
	feed.LastErrorAt = &now
	if saveErr := database.DB.Save(feed).Error; saveErr != nil {
		app.Logger.Error().Str("feed_url", feed.URL).Err(saveErr).Msg("Error saving feed fetch failure")
	}

	AddLogEntry("error", feed.URL, fmt.Sprintf("Failed to fetch feed: %v", err))
}

// upsertFeedItem inserts a new feed entry or updates its existing database record.
// Arguments:
// feedID links the entry to its parent feed and scopes the duplicate-entry lookup.
// item is the parsed entry to insert or update under feedID.
func upsertFeedItem(feedID uint, item *gofeed.Item) (created, updated bool, err error) {
	guid := item.GUID
	if guid == "" {
		guid = item.Link
	}

	var publishedAt *time.Time
	if item.PublishedParsed != nil {
		publishedAt = item.PublishedParsed
	} else if item.UpdatedParsed != nil {
		publishedAt = item.UpdatedParsed
	}

	description := validation.SanitizeHTML(item.Description)
	content := validation.SanitizeHTML(getItemContent(item))
	author := getItemAuthor(item)

	var existingItem models.Item
	result := database.DB.Where("guid = ? AND feed_id = ?", guid, feedID).First(&existingItem)

	switch {
	case errors.Is(result.Error, gorm.ErrRecordNotFound):
		newItem := models.Item{
			FeedID:      feedID,
			Title:       item.Title,
			Link:        item.Link,
			Description: description,
			Content:     content,
			Author:      author,
			PublishedAt: publishedAt,
			GUID:        guid,
		}
		if err := database.DB.Create(&newItem).Error; err != nil {
			return false, false, err
		}
		return true, false, nil
	case result.Error != nil:
		return false, false, result.Error
	default:
		existingItem.Title = item.Title
		existingItem.Link = item.Link
		existingItem.Description = description
		existingItem.Content = content
		existingItem.Author = author
		if publishedAt != nil {
			existingItem.PublishedAt = publishedAt
		}
		if err := database.DB.Save(&existingItem).Error; err != nil {
			return false, false, err
		}
		return false, true, nil
	}
}

// getItemContent chooses and sanitizes the best available entry content.
// Arguments:
// item supplies the content and description candidates for the stored item body.
func getItemContent(item *gofeed.Item) string {
	if item.Content != "" {
		return item.Content
	}
	return item.Description
}

// getItemAuthor returns the entry author name or an empty string if unavailable.
// Arguments:
// item supplies the author fields used to determine the stored item's author name.
func getItemAuthor(item *gofeed.Item) string {
	if item.Author != nil && item.Author.Name != "" {
		return item.Author.Name
	}
	if len(item.Authors) > 0 && item.Authors[0].Name != "" {
		return item.Authors[0].Name
	}
	return ""
}
