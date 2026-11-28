// Этот файл обрабатывает общедоступные страницы и конечные точки записей главной страницы, лент и тестовых данных.
package handlers

import (
	"fmt"
	"html/template"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go-rss-ui/database"
	"go-rss-ui/models"
	"go-rss-ui/validation"
)

// Home отображает общедоступную главную страницу и записи лент.
func Home(c *gin.Context) {
	var items []models.Item
	model := database.DB.Model(&models.Item{}).Preload("Feed").Order("created_at DESC")

	// Отфильтровать по feed_id, если он указан.
	if feedID := c.Query("feed_id"); feedID != "" {
		model = model.Where("feed_id = ?", feedID)
	}

	page := database.Paginator.With(model).Request(c.Request).Response(&items)

	// Очистить HTML каждой записи и преобразовать его в template.HTML.
	type ItemWithSanitizedContent struct {
		models.Item
		SanitizedContent template.HTML
	}
	itemsWithSanitized := make([]ItemWithSanitizedContent, len(items))
	for i, item := range items {
		itemsWithSanitized[i] = ItemWithSanitizedContent{
			Item:             item,
			SanitizedContent: template.HTML(validation.SanitizeHTML(item.Content)),
		}
	}

	// Получить последние 20 лент с записями, отсортированных по времени создания самой новой записи.
	// Получить идентификаторы лент и время их последних записей, затем загрузить сами ленты.
	type FeedWithLatestItem struct {
		FeedID              uint      `gorm:"column:feed_id"`
		LatestItemCreatedAt time.Time `gorm:"column:latest_item_created_at"`
	}
	var feedIDsWithLatest []FeedWithLatestItem
	database.DB.Raw(`
		SELECT feed_id, MAX(created_at) as latest_item_created_at
		FROM items
		GROUP BY feed_id
		ORDER BY latest_item_created_at DESC
		LIMIT 20
	`).Scan(&feedIDsWithLatest)

	// Извлечь идентификаторы лент.
	feedIDs := make([]uint, len(feedIDsWithLatest))
	for i, f := range feedIDsWithLatest {
		feedIDs[i] = f.FeedID
	}

	var recentFeeds []models.Feed
	if len(feedIDs) > 0 {
		// Создать карту для сохранения порядка.
		feedMap := make(map[uint]models.Feed)
		database.DB.Where("id IN ?", feedIDs).Find(&recentFeeds)
		for _, feed := range recentFeeds {
			feedMap[feed.ID] = feed
		}
		// Упорядочить согласно последовательности feedIDs.
		recentFeeds = make([]models.Feed, 0, len(feedIDs))
		for _, id := range feedIDs {
			if feed, ok := feedMap[id]; ok {
				recentFeeds = append(recentFeeds, feed)
			}
		}
	}

	// Сформировать URL пагинации с feed_id, если он задан.
	paginationURL := "/"
	if feedID := c.Query("feed_id"); feedID != "" {
		paginationURL = fmt.Sprintf("/?feed_id=%s", feedID)
	}

	data := gin.H{
		"title":       "RSS Feeds",
		"items":       itemsWithSanitized,
		"recentFeeds": recentFeeds,
		"feedID":      c.Query("feed_id"),
	}

	// Добавить данные пагинации.
	data = addPaginationData(data, page, paginationURL, "items")

	data = getTemplateData(c, data)
	c.HTML(http.StatusOK, "index.html", data)
}

// PublicFeeds возвращает общедоступный список лент в формате JSON.
func PublicFeeds(c *gin.Context) {
	var feeds []models.Feed
	model := database.DB.Model(&models.Feed{}).Order("created_at DESC")
	page := database.Paginator.With(model).Request(c.Request).Response(&feeds)

	data := gin.H{
		"title": "All Feeds",
		"feeds": feeds,
	}

	// Добавить данные пагинации.
	data = addPaginationData(data, page, "/feeds", "feeds")

	data = getTemplateData(c, data)
	c.HTML(http.StatusOK, "all_feeds.html", data)
}

// TestFeeds предоставляет тестовые ленты, используемые тестами Cypress.
func TestFeeds(c *gin.Context) {
	filepath := c.Param("filepath")

	// Обработать конечные точки ошибок.
	if filepath == "/error404.xml" {
		c.Header("Content-Type", "text/plain")
		c.String(http.StatusNotFound, "404 Not Found")
		return
	}
	if filepath == "/error500.xml" {
		c.Header("Content-Type", "text/plain")
		c.String(http.StatusInternalServerError, "500 Internal Server Error")
		return
	}

	// Для остальных путей отдать статический файл.
	c.File("./test_feeds" + filepath)
}
