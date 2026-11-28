// Этот файл отображает страницу глобальных настроек загрузки лент и обновляет параметры.
package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"go-rss-ui/services"
)

// ShowSettings отображает настраиваемый интервал загрузки лент.
func ShowSettings(c *gin.Context) {
	interval := strconv.Itoa(services.GetFeedFetchIntervalSeconds())
	renderSettings(c, http.StatusOK, "", interval)
}

// UpdateSettings проверяет и сохраняет настройки приложения, отправленные администратором.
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

// renderSettings отображает форму настроек с текущими значениями и сообщением о результате.
// status — HTTP-код ответа при отображении формы настроек.
// errorMessage — ошибка проверки или операции, отображаемая рядом с формой настроек.
// interval — текущий глобальный интервал загрузки, отображаемый в форме настроек.
func renderSettings(c *gin.Context, status int, errorMessage, interval string) {
	data := getTemplateData(c, gin.H{
		"title":                    "Settings",
		"feedFetchIntervalSeconds": interval,
		"error":                    errorMessage,
	})
	c.HTML(status, "settings.html", data)
}
