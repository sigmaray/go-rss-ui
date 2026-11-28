// Этот файл обрабатывает страницы администратора и операции просмотра, загрузки и удаления записей лент.
package handlers

import (
	"fmt"
	"html/template"
	"log"
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"go-rss-ui/database"
	"go-rss-ui/models"
	"go-rss-ui/services"
	"go-rss-ui/validation"
)

// Обработчики записей.
func ItemsIndex(c *gin.Context) {
	var items []models.Item
	model := database.DB.Model(&models.Item{}).Preload("Feed")

	// Отфильтровать по ленте, если она указана.
	if feedID := c.Query("feed_id"); feedID != "" {
		model = model.Where("feed_id = ?", feedID)
	}

	model = model.Order("created_at DESC")
	page := database.Paginator.With(model).Request(c.Request).Response(&items)

	data := gin.H{
		"title": "Items",
		"items": page.Items,
	}

	data = addPaginationData(data, page, "/admin/items", "items")

	// Проверить параметр ошибки запроса для обратной совместимости.
	if queryError := c.Query("error"); queryError != "" {
		if _, exists := c.Get("error"); !exists {
			data["error"] = queryError
		}
	}

	data = getTemplateData(c, data)
	c.HTML(http.StatusOK, "items/index.html", data)
}

// ShowItem отображает страницу подробностей отдельной записи ленты.
func ShowItem(c *gin.Context) {
	id := c.Param("id")

	var item models.Item
	if err := database.DB.Preload("Feed").First(&item, id).Error; err != nil {
		// Показать страницу 404 вместо перенаправления.
		data := getTemplateData(c, gin.H{
			"title": "404 - Item Not Found",
			"error": "Item not found",
		})
		c.HTML(http.StatusNotFound, "items/show.html", data)
		return
	}

	// Очистить HTML перед отображением (дополнительная защита; данные уже очищаются при сохранении).
	sanitizedDescription := validation.SanitizeHTML(item.Description)
	sanitizedContent := validation.SanitizeHTML(item.Content)

	// Преобразовать Description и Content в template.HTML для безопасного отображения HTML.
	itemData := gin.H{
		"ID":          item.ID,
		"FeedID":      item.FeedID,
		"Title":       item.Title,
		"Link":        item.Link,
		"Author":      item.Author,
		"PublishedAt": item.PublishedAt,
		"CreatedAt":   item.CreatedAt,
		"UpdatedAt":   item.UpdatedAt,
		"Feed":        item.Feed,
		"Description": template.HTML(sanitizedDescription),
		"Content":     template.HTML(sanitizedContent),
	}

	data := getTemplateData(c, gin.H{
		"title": item.Title,
		"item":  itemData,
	})
	c.HTML(http.StatusOK, "items/show.html", data)
}

// DeleteAllItems удаляет все записи лент из базы данных.
func DeleteAllItems(c *gin.Context) {
	session := sessions.Default(c)
	result := database.DB.Delete(&models.Item{}, "1 = 1")
	if result.Error != nil {
		addFlashError(session, "Failed to delete all items")
		saveSession(session)
		c.Redirect(http.StatusFound, "/admin/items")
		return
	}
	addFlashSuccess(session, "All items deleted successfully")
	saveSession(session)
	c.Redirect(http.StatusFound, "/admin/items")
}

// FetchFeedItems немедленно загружает и обновляет записи одной ленты.
func FetchFeedItems(c *gin.Context) {
	session := sessions.Default(c)
	var feeds []models.Feed
	database.DB.Find(&feeds)

	if len(feeds) == 0 {
		addFlashError(session, "No feeds available")
		saveSession(session)
		c.Redirect(http.StatusFound, "/admin/items")
		return
	}

	itemsCreated, itemsUpdated, errors := services.ProcessAllFeeds()

	successMsg := fmt.Sprintf("Fetched items: %d created, %d updated", itemsCreated, itemsUpdated)
	if errors > 0 {
		successMsg += fmt.Sprintf(", %d errors", errors)
	}
	addFlashSuccess(session, successMsg)
	if err := session.Save(); err != nil {
		log.Printf("Error saving session in FetchFeedItems: %v", err)
	}
	c.Redirect(http.StatusFound, "/admin/items")
}
