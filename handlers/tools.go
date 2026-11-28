// This file provides the Cypress-only tools page and test-mode access check.
package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go-rss-ui/config"
)

// ShowTools renders the Cypress-only tools page when test mode is enabled.
func ShowTools(c *gin.Context) {
	if !requireCypressMode(c) {
		return
	}

	data := getTemplateData(c, gin.H{
		"title": "Tools",
	})
	c.HTML(http.StatusOK, "tools.html", data)
}

// requireCypressMode aborts the request unless Cypress test mode is enabled.
func requireCypressMode(c *gin.Context) bool {
	if config.IsCypressMode() {
		return true
	}

	c.JSON(http.StatusForbidden, gin.H{"error": "Tools are only available when CYPRESS=true"})
	return false
}
