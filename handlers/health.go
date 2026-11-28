// Этот файл реализует HTTP-конечную точку проверки работоспособности сервера.
package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Health отвечает на проверки доступности сервера и состояния контейнера.
func Health(c *gin.Context) {
	if c.Request.Method == http.MethodHead {
		c.Status(http.StatusOK)
		return
	}
	c.String(http.StatusOK, "ok")
}
