// Этот файл загружает RSS-ленты, сохраняет и обновляет записи и запускает фоновый обработчик.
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

// ProcessAllFeeds загружает все активные ленты и возвращает число записей и ошибок.
func ProcessAllFeeds() (itemsCreated, itemsUpdated, errorsCount int) {
	return ProcessFeedsWithFilter(true)
}

// ProcessFeedsWithFilter загружает активные ленты, при необходимости включая тестовые.
// Параметры:
// includeTest определяет, включать ли тестовые ленты в обработку.
func ProcessFeedsWithFilter(includeTest bool) (itemsCreated, itemsUpdated, errorsCount int) {
	ensurePrimaryDatabase()

	var feeds []models.Feed
	query := database.DB.Where("active = ?", true)
	if includeTest {
		query = query.Find(&feeds)
	} else {
		query = query.Where("url NOT LIKE ?", "%/test_feeds/%").Find(&feeds)
	}
	if query.Error != nil {
		app.Logger.Error().Err(query.Error).Msg("Failed to load feeds for fetch")
		return 0, 0, 1
	}

	if len(feeds) == 0 {
		return 0, 0, 0
	}
	return processFeeds(feeds)
}

// ProcessDueFeeds загружает ленты, для которых наступило запланированное время загрузки.
// Параметры:
// includeTest определяет, включать ли тестовые ленты в обработку.
func ProcessDueFeeds(includeTest bool) (itemsCreated, itemsUpdated, errorsCount int) {
	ensurePrimaryDatabase()

	var feeds []models.Feed
	query := database.DB.Where("active = ?", true)
	if !includeTest {
		query = query.Where("url NOT LIKE ?", "%/test_feeds/%")
	}
	if err := query.Find(&feeds).Error; err != nil {
		app.Logger.Error().Err(err).Msg("Failed to load feeds for scheduled fetch")
		return 0, 0, 1
	}

	now := time.Now()
	globalInterval := GetFeedFetchIntervalSeconds()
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
	return processFeeds(dueFeeds)
}

// processFeeds параллельно загружает переданные ленты и суммирует результаты.
// Параметры:
// feeds содержит записи лент для обработки в этой операции.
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

// NextFeedFetchIntervalSeconds возвращает наименьший интервал среди активных лент.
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

// feedCheckIntervalSeconds выбирает индивидуальный интервал ленты или глобальное значение по умолчанию.
// Параметры:
// feed — запись ленты, для которой проверяется индивидуальный интервал перед планированием загрузки.
// globalInterval — общий интервал загрузки, используемый, если для ленты не задан отдельный.
func feedCheckIntervalSeconds(feed models.Feed, globalInterval int) int {
	if feed.CheckIntervalSeconds == nil || *feed.CheckIntervalSeconds < 1 || *feed.CheckIntervalSeconds > models.MaxFeedCheckIntervalSeconds {
		return globalInterval
	}
	return *feed.CheckIntervalSeconds
}

// ProcessSingleFeed загружает ленту по идентификатору и сообщает число записей.
// Параметры:
// feedID — идентификатор ленты, записи которой нужно загрузить немедленно.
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

// StartBackgroundFeedFetcher запускает периодический обработчик лент, ожидающих загрузки.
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

// processFeed загружает, разбирает и сохраняет записи одной ленты.
// Параметры:
// feed — запись источника, URL которой загружается и состояние которой обновляется.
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

// processParsedFeed сохраняет разобранные записи и обновляет метаданные загрузки ленты.
// Параметры:
// feed — запись источника для обновления метаданными и записями из parsedFeed.
// parsedFeed содержит метаданные ленты и записи для сохранения.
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

// updateFeedAfterSuccess сохраняет время успешной загрузки и метаданные ленты.
// Параметры:
// feed — запись источника, в которой обновляются заголовок, описание и время успешной загрузки.
// parsedFeed содержит заголовок и описание для сохранения в feed.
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

// recordFeedFetchError записывает ошибку загрузки и обновляет состояние ошибки ленты.
// Параметры:
// feed — запись источника, в которой сохраняются состояние загрузки и сообщение об ошибке.
// err — ошибка, возникшая при неудачной загрузке или разборе ленты.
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

// upsertFeedItem добавляет новую запись ленты или обновляет существующую запись в базе данных.
// Параметры:
// feedID связывает запись с родительской лентой и ограничивает область поиска дубликатов.
// item — разобранная запись для добавления или обновления в feedID.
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

// getItemContent выбирает и очищает наиболее подходящее содержимое записи.
// Параметры:
// item содержит варианты содержимого и описания для тела сохраняемой записи.
func getItemContent(item *gofeed.Item) string {
	if item.Content != "" {
		return item.Content
	}
	return item.Description
}

// getItemAuthor возвращает имя автора записи или пустую строку, если имя недоступно.
// Параметры:
// item содержит поля автора, используемые для определения имени автора записи.
func getItemAuthor(item *gofeed.Item) string {
	if item.Author != nil && item.Author.Name != "" {
		return item.Author.Name
	}
	if len(item.Authors) > 0 && item.Authors[0].Name != "" {
		return item.Authors[0].Name
	}
	return ""
}
