// Этот файл определяет middleware авторизации веб-приложения и общий контекст шаблонов.
package handlers

import (
	"log"
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"go-rss-ui/app"
	"go-rss-ui/config"
	"go-rss-ui/database"
	"go-rss-ui/models"
)

// AuthRequired перенаправляет неавторизованные запросы на страницу входа.
func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		session := sessions.Default(c)
		userID := session.Get("user")
		if userID == nil {
			app.Logger.Debug().Msg("User not logged in")
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}

		// Проверить, существует ли пользователь в базе данных.
		var user models.User
		userIDUint, ok := userID.(uint)
		if !ok {
			// Попытаться преобразовать из float64 (числа JSON часто имеют этот тип).
			if userIDFloat, ok := userID.(float64); ok {
				userIDUint = uint(userIDFloat)
			} else {
				app.Logger.Warn().Msg("Invalid user ID type in session")
				session.Clear()
				saveSession(session)
				c.Redirect(http.StatusFound, "/login")
				c.Abort()
				return
			}
		}

		result := database.DB.First(&user, userIDUint)
		if result.Error != nil {
			app.Logger.Warn().Uint("user_id", userIDUint).Msg("User not found in database, invalidating session")
			session.Clear()
			saveSession(session)
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}

		c.Next()
	}
}

// AddAuthInfo добавляет в контекст всех запросов сведения об авторизации, flash-сообщения и режим CYPRESS.
func AddAuthInfo() gin.HandlerFunc {
	return func(c *gin.Context) {
		session := sessions.Default(c)

		// Обработать авторизацию.
		userID := session.Get("user")
		if userID != nil {
			// Преобразовать идентификатор пользователя в uint.
			var userIDUint uint
			if id, ok := userID.(uint); ok {
				userIDUint = id
			} else if idFloat, ok := userID.(float64); ok {
				userIDUint = uint(idFloat)
			} else {
				c.Set("isAuthenticated", false)
			}

			if userIDUint > 0 {
				// Загрузить пользователя из базы данных, чтобы получить имя.
				var user models.User
				if err := database.DB.First(&user, userIDUint).Error; err == nil {
					c.Set("isAuthenticated", true)
					c.Set("username", user.Username)
					c.Set("userID", userIDUint)
				} else {
					c.Set("isAuthenticated", false)
				}
			}
		} else {
			c.Set("isAuthenticated", false)
		}

		// Получить flash-сообщения и добавить в контекст.
		successMsg, errorMsg := getFlashMessages(session)
		if successMsg != "" {
			c.Set("success", successMsg)
		}
		if errorMsg != "" {
			c.Set("error", errorMsg)
		}
		// Сохранить сессию после чтения flash-сообщений.
		if err := session.Save(); err != nil {
			log.Printf("Error saving session in AddAuthInfo: %v", err)
		}

		// Добавить сведения о режиме CYPRESS.
		c.Set("isCypressMode", config.IsCypressMode())

		c.Next()
	}
}
