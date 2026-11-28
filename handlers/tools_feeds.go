package handlers

import (
	"fmt"
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"go-rss-ui/services"
)

func DisableAllFeeds(c *gin.Context) {
	setAllFeedsActive(c, false)
}

func EnableAllFeeds(c *gin.Context) {
	setAllFeedsActive(c, true)
}

func setAllFeedsActive(c *gin.Context, active bool) {
	if !requireCypressMode(c) {
		return
	}

	count, err := services.SetAllFeedsActive(active)
	session := sessions.Default(c)
	if err != nil {
		state := "inactive"
		if active {
			state = "active"
		}
		addFlashError(session, fmt.Sprintf("Failed to set feeds %s: %v", state, err))
		saveSession(session)
		c.Redirect(http.StatusFound, "/tools")
		return
	}

	state := "inactive"
	if active {
		state = "active"
	}
	addFlashSuccess(session, fmt.Sprintf("Set %d feed(s) %s", count, state))
	saveSession(session)
	c.Redirect(http.StatusFound, "/tools")
}
