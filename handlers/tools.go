// Этот файл предоставляет страницу инструментов Cypress и проверку доступа в тестовом режиме.
package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go-rss-ui/config"
)

// ShowTools отображает страницу инструментов Cypress, если включён тестовый режим.
func ShowTools(c *gin.Context) {
	if !requireCypressMode(c) {
		return
	}

	data := getTemplateData(c, gin.H{
		"title": "Tools",
	})
	c.HTML(http.StatusOK, "tools.html", data)
}

// requireCypressMode прерывает запрос, если режим Cypress не включён.
func requireCypressMode(c *gin.Context) bool {
	if config.IsCypressMode() {
		return true
	}

	c.JSON(http.StatusForbidden, gin.H{"error": "Tools are only available when CYPRESS=true"})
	return false
}
