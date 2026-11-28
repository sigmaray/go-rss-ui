// This file renders and updates the global feed-fetch settings page.
package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"go-rss-ui/services"
)

// ShowSettings renders the configurable feed-fetch interval.
func ShowSettings(c *gin.Context) {
	interval := strconv.Itoa(services.GetFeedFetchIntervalSeconds())
	renderSettings(c, http.StatusOK, "", interval)
}

// UpdateSettings validates and saves application settings submitted by an administrator.
func UpdateSettings(c *gin.Context) {
	intervalValue := strings.TrimSpace(c.PostForm("feed_fetch_interval_seconds"))
	interval, err := strconv.Atoi(intervalValue)
	if err != nil || interval < 1 {
		renderSettings(c, http.StatusBadRequest, "Feed fetch interval must be a positive number of seconds.", intervalValue)
		return
	}

	if err := services.UpdateFeedFetchIntervalSeconds(interval); err != nil {
		renderSettings(c, http.StatusBadRequest, err.Error(), intervalValue)
		return
	}

	session := sessions.Default(c)
	addFlashSuccess(session, "Settings saved successfully")
	saveSession(session)
	c.Redirect(http.StatusFound, "/admin/settings")
}

// renderSettings displays the settings form with its current values and result message.
// status is the HTTP status code to return when rendering the settings form.
// errorMessage is the validation or operation error shown beside the settings form.
// interval is the current global fetch interval shown in the settings form.
func renderSettings(c *gin.Context, status int, errorMessage, interval string) {
	data := getTemplateData(c, gin.H{
		"title":                    "Settings",
		"feedFetchIntervalSeconds": interval,
		"error":                    errorMessage,
	})
	c.HTML(status, "settings.html", data)
}
