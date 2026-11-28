// This file implements the Cypress-only endpoint for executing SQL statements.
package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go-rss-ui/services"
)

// ExecuteSQL runs a SQL statement in Cypress test mode.
func ExecuteSQL(c *gin.Context) {
	if !requireCypressMode(c) {
		return
	}

	sqlQuery := c.PostForm("sql")
	if sqlQuery == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "SQL query is required"})
		return
	}

	result, err := services.RunSQLQuery(sqlQuery)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"columns": result.Columns,
		"rows":    result.Rows,
		"count":   len(result.Rows),
	})
}
