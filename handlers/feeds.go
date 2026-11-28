// Этот файл обрабатывает страницы администратора и операции создания, изменения, загрузки и удаления лент.
package handlers

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"go-rss-ui/config"
	"go-rss-ui/database"
	"go-rss-ui/models"
	"go-rss-ui/services"
	"go-rss-ui/validation"
)

// Обработчики лент.
func FeedsIndex(c *gin.Context) {
	var feeds []models.Feed
	model := database.DB.Model(&models.Feed{}).Order("created_at DESC")
	page := database.Paginator.With(model).Request(c.Request).Response(&feeds)

	data := gin.H{
		"title": "Feed Management",
		"feeds": page.Items,
	}

	// Добавить данные пагинации.
	data = addPaginationData(data, page, "/admin/feeds", "feeds")

	data = getTemplateData(c, data)
	c.HTML(http.StatusOK, "feeds/index.html", data)
}

// ShowCreateFeedForm отображает форму добавления RSS-ленты.
func ShowCreateFeedForm(c *gin.Context) {
	data := getTemplateData(c, gin.H{
		"title":                "Create New Feed",
		"active":               true,
		"checkIntervalSeconds": "",
	})
	c.HTML(http.StatusOK, "feeds/create.html", data)
}

// CreateFeed проверяет данные и сохраняет новую RSS-ленту.
func CreateFeed(c *gin.Context) {
	// Создать структуру входных данных из формы.
	input := validation.FeedInput{
		URL: c.PostForm("url"),
	}
	active := c.PostForm("active") == "true" || c.PostForm("active") == "on"
	checkIntervalValue := strings.TrimSpace(c.PostForm("check_interval_seconds"))
	checkInterval, intervalErr := parseOptionalFeedCheckInterval(checkIntervalValue)
	if intervalErr != nil {
		data := getTemplateData(c, gin.H{
			"title":                "Create New Feed",
			"error":                intervalErr.Error(),
			"url":                  input.URL,
			"active":               active,
			"checkIntervalSeconds": checkIntervalValue,
		})
		c.HTML(http.StatusBadRequest, "feeds/create.html", data)
		return
	}

	// Проверить входные данные с помощью validator/v10.
	if err := validation.ValidateStruct(input); err != nil {
		data := getTemplateData(c, gin.H{
			"title":                "Create New Feed",
			"error":                validation.FormatValidationErrors(err),
			"url":                  input.URL,
			"active":               active,
			"checkIntervalSeconds": checkIntervalValue,
		})
		c.HTML(http.StatusBadRequest, "feeds/create.html", data)
		return
	}

	// Проверить, существует ли URL ленты.
	var existingFeed models.Feed
	if err := database.DB.Where("url = ?", input.URL).First(&existingFeed).Error; err == nil {
		data := getTemplateData(c, gin.H{
			"title":                "Create New Feed",
			"error":                "Feed URL already exists",
			"url":                  input.URL,
			"active":               active,
			"checkIntervalSeconds": checkIntervalValue,
		})
		c.HTML(http.StatusBadRequest, "feeds/create.html", data)
		return
	}

	var checkIntervalDBValue interface{}
	if checkInterval != nil {
		checkIntervalDBValue = *checkInterval
	}
	if err := database.DB.Model(&models.Feed{}).Create(map[string]interface{}{
		"url":                    input.URL,
		"active":                 active,
		"check_interval_seconds": checkIntervalDBValue,
	}).Error; err != nil {
		if isUniqueConstraintError(err) {
			data := getTemplateData(c, gin.H{
				"title":                "Create New Feed",
				"error":                "Feed URL already exists",
				"url":                  input.URL,
				"active":               active,
				"checkIntervalSeconds": checkIntervalValue,
			})
			c.HTML(http.StatusBadRequest, "feeds/create.html", data)
			return
		}
		data := getTemplateData(c, gin.H{
			"title":                "Create New Feed",
			"error":                "Failed to create feed: " + err.Error(),
			"url":                  input.URL,
			"active":               active,
			"checkIntervalSeconds": checkIntervalValue,
		})
		c.HTML(http.StatusInternalServerError, "feeds/create.html", data)
		return
	}
	services.NotifyFeedScheduleChanged()

	session := sessions.Default(c)
	addFlashSuccess(session, "Feed created successfully")
	if err := session.Save(); err != nil {
		log.Printf("Error saving session in CreateFeed: %v", err)
	}
	c.Redirect(http.StatusFound, "/admin/feeds")
}

// ShowEditFeedForm отображает форму изменения существующей RSS-ленты.
func ShowEditFeedForm(c *gin.Context) {
	id := c.Param("id")
	session := sessions.Default(c)

	var feed models.Feed
	if err := database.DB.First(&feed, id).Error; err != nil {
		addFlashError(session, "Feed not found")
		saveSession(session)
		c.Redirect(http.StatusFound, "/admin/feeds")
		return
	}

	data := getTemplateData(c, gin.H{
		"title":                "Edit Feed",
		"feed":                 feed,
		"checkIntervalSeconds": formatOptionalFeedCheckInterval(feed.CheckIntervalSeconds),
	})
	c.HTML(http.StatusOK, "feeds/edit.html", data)
}

// EditFeed проверяет и сохраняет изменения существующей RSS-ленты.
func EditFeed(c *gin.Context) {
	id := c.Param("id")
	url := c.PostForm("url")
	active := c.PostForm("active") == "true" || c.PostForm("active") == "on"
	checkIntervalValue := strings.TrimSpace(c.PostForm("check_interval_seconds"))

	var feed models.Feed
	if err := database.DB.First(&feed, id).Error; err != nil {
		data := getTemplateData(c, gin.H{
			"title": "Edit Feed",
			"error": "Feed not found",
			"feed":  feed,
		})
		c.HTML(http.StatusNotFound, "feeds/edit.html", data)
		return
	}

	input := validation.FeedInput{URL: url}
	feed.Active = active
	checkInterval, intervalErr := parseOptionalFeedCheckInterval(checkIntervalValue)
	if intervalErr != nil {
		data := getTemplateData(c, gin.H{
			"title":                "Edit Feed",
			"error":                intervalErr.Error(),
			"feed":                 feed,
			"checkIntervalSeconds": checkIntervalValue,
		})
		c.HTML(http.StatusBadRequest, "feeds/edit.html", data)
		return
	}
	if err := validation.ValidateStruct(input); err != nil {
		data := getTemplateData(c, gin.H{
			"title":                "Edit Feed",
			"error":                validation.FormatValidationErrors(err),
			"feed":                 feed,
			"checkIntervalSeconds": checkIntervalValue,
		})
		c.HTML(http.StatusBadRequest, "feeds/edit.html", data)
		return
	}

	var existingFeed models.Feed
	if err := database.DB.Where("url = ? AND id != ?", input.URL, id).First(&existingFeed).Error; err == nil {
		data := getTemplateData(c, gin.H{
			"title":                "Edit Feed",
			"error":                "Feed URL already exists",
			"feed":                 feed,
			"checkIntervalSeconds": checkIntervalValue,
		})
		c.HTML(http.StatusBadRequest, "feeds/edit.html", data)
		return
	}

	feed.URL = input.URL
	feed.Active = active
	feed.CheckIntervalSeconds = checkInterval
	if err := database.DB.Save(&feed).Error; err != nil {
		if isUniqueConstraintError(err) {
			data := getTemplateData(c, gin.H{
				"title":                "Edit Feed",
				"error":                "Feed URL already exists",
				"feed":                 feed,
				"checkIntervalSeconds": checkIntervalValue,
			})
			c.HTML(http.StatusBadRequest, "feeds/edit.html", data)
			return
		}
		data := getTemplateData(c, gin.H{
			"title":                "Edit Feed",
			"error":                "Failed to update feed: " + err.Error(),
			"feed":                 feed,
			"checkIntervalSeconds": checkIntervalValue,
		})
		c.HTML(http.StatusInternalServerError, "feeds/edit.html", data)
		return
	}
	services.NotifyFeedScheduleChanged()

	session := sessions.Default(c)
	addFlashSuccess(session, "Feed updated successfully")
	saveSession(session)
	c.Redirect(http.StatusFound, "/admin/feeds")
}

// parseOptionalFeedCheckInterval разбирает необязательный интервал загрузки ленты в секундах.
// Параметры:
// value — переданный текст интервала для разбора и проверки перед сохранением.
func parseOptionalFeedCheckInterval(value string) (*int, error) {
	if value == "" {
		return nil, nil
	}
	interval, err := strconv.Atoi(value)
	if err != nil || interval < 1 || interval > models.MaxFeedCheckIntervalSeconds {
		return nil, fmt.Errorf("check interval must be a whole number between 1 and %d seconds", models.MaxFeedCheckIntervalSeconds)
	}
	return &interval, nil
}

// formatOptionalFeedCheckInterval форматирует необязательный интервал для поля формы.
// Параметры:
// interval — необязательный интервал загрузки конкретной ленты в секундах.
func formatOptionalFeedCheckInterval(interval *int) string {
	if interval == nil {
		return ""
	}
	return strconv.Itoa(*interval)
}

// FetchSingleFeed запрашивает немедленную загрузку ленты.
func FetchSingleFeed(c *gin.Context) {
	id := c.Param("id")
	session := sessions.Default(c)

	var feed models.Feed
	if err := database.DB.First(&feed, id).Error; err != nil {
		addFlashError(session, "Feed not found")
		saveSession(session)
		c.Redirect(http.StatusFound, "/admin/feeds")
		return
	}

	itemsCreated, itemsUpdated, err := services.ProcessSingleFeed(feed.ID)
	if err != nil {
		addFlashError(session, fmt.Sprintf("Failed to fetch feed: %v", err))
		saveSession(session)
		c.Redirect(http.StatusFound, "/admin/feeds")
		return
	}

	successMsg := fmt.Sprintf("Feed fetched successfully: %d items created, %d items updated", itemsCreated, itemsUpdated)
	addFlashSuccess(session, successMsg)
	saveSession(session)
	c.Redirect(http.StatusFound, "/admin/feeds")
}

// DeleteFeed удаляет ленту и связанные с ней записи.
func DeleteFeed(c *gin.Context) {
	id := c.Param("id")
	session := sessions.Default(c)

	var feed models.Feed
	if err := database.DB.First(&feed, id).Error; err != nil {
		addFlashError(session, "Feed not found")
		saveSession(session)
		c.Redirect(http.StatusFound, "/admin/feeds")
		return
	}

	// Записи будут удалены автоматически из-за ограничения CASCADE.
	if err := database.DB.Unscoped().Delete(&feed).Error; err != nil {
		addFlashError(session, "Failed to delete feed: "+err.Error())
		saveSession(session)
		c.Redirect(http.StatusFound, "/admin/feeds")
		return
	}
	services.NotifyFeedScheduleChanged()

	addFlashSuccess(session, "Feed deleted successfully")
	saveSession(session)
	c.Redirect(http.StatusFound, "/admin/feeds")
}

// DeleteAllFeeds удаляет все ленты и связанные с ними записи.
func DeleteAllFeeds(c *gin.Context) {
	session := sessions.Default(c)

	// Удалить все ленты (записи будут удалены автоматически из-за ограничения CASCADE).
	result := database.DB.Unscoped().Delete(&models.Feed{}, "1 = 1")
	if result.Error != nil {
		addFlashError(session, "Failed to delete all feeds")
		saveSession(session)
		c.Redirect(http.StatusFound, "/admin/feeds")
		return
	}
	services.NotifyFeedScheduleChanged()

	addFlashSuccess(session, "All feeds deleted successfully")
	saveSession(session)
	c.Redirect(http.StatusFound, "/admin/feeds")
}

// SeedFeeds добавляет ленты приложения по умолчанию в базу данных.
func SeedFeeds(c *gin.Context) {
	// Проверить, вызван ли обработчик из /tools (требуется режим CYPRESS).
	if c.Request.URL.Path == "/tools/seed-feeds" {
		if !config.IsCypressMode() {
			c.JSON(http.StatusForbidden, gin.H{"error": "Tools are only available when CYPRESS=true"})
			return
		}
	}

	session := sessions.Default(c)

	result := services.SeedFeeds()

	successMsg := fmt.Sprintf("Seeded feeds: %d created", result.Created)
	if result.Existed > 0 {
		successMsg += fmt.Sprintf(", %d already existed", result.Existed)
	}
	if result.Errors > 0 {
		successMsg += fmt.Sprintf(", %d errors", result.Errors)
	}

	addFlashSuccess(session, successMsg)
	saveSession(session)

	// Перенаправить в зависимости от источника запроса.
	if c.Request.URL.Path == "/tools/seed-feeds" {
		c.Redirect(http.StatusFound, "/tools")
	} else {
		c.Redirect(http.StatusFound, "/admin/feeds")
	}
}

// ShowFeed отображает страницу сведений об одной RSS-ленте.
func ShowFeed(c *gin.Context) {
	id := c.Param("id")
	session := sessions.Default(c)

	var feed models.Feed
	if err := database.DB.First(&feed, id).Error; err != nil {
		addFlashError(session, "Feed not found")
		saveSession(session)
		c.Redirect(http.StatusFound, "/admin/feeds")
		return
	}

	// Получить записи этой ленты с пагинацией.
	var items []models.Item
	model := database.DB.Model(&models.Item{}).Where("feed_id = ?", feed.ID).Order("created_at DESC")
	page := database.Paginator.With(model).Request(c.Request).Response(&items)

	data := gin.H{
		"title": "Feed Details",
		"feed":  feed,
		"items": page.Items,
	}

	// Добавить данные пагинации.
	data = addPaginationData(data, page, fmt.Sprintf("/admin/feeds/%s", id), "items")

	data = getTemplateData(c, data)
	c.HTML(http.StatusOK, "feeds/show.html", data)
}
