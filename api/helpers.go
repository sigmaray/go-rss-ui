// Этот файл содержит общие функции REST API для идентификаторов запросов, ошибок проверки и ошибок базы данных.
package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"go-rss-ui/validation"
	"gorm.io/gorm"
)

// parseID считывает положительный идентификатор ресурса из пути запроса.
func parseID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid id"})
		return 0, false
	}
	return uint(id), true
}

// validationError формирует ответ об ошибке клиента для некорректных данных запроса.
// err — ошибка проверки, которую нужно включить в HTTP-ответ 400.
func validationError(c *gin.Context, err error) {
	c.JSON(http.StatusBadRequest, ErrorResponse{Error: validation.FormatValidationErrors(err)})
}

// notFound формирует ответ «не найдено» для указанного ресурса.
// resource — тип записи, указанный в ответе «не найдено».
func notFound(c *gin.Context, resource string) {
	c.JSON(http.StatusNotFound, ErrorResponse{Error: resource + " not found"})
}

// isUniqueConstraintError сообщает, является ли err нарушением уникальности базы данных.
// Параметры:
// err — ошибка базы данных, проверяемая на дубликат или нарушение уникального ключа.
func isUniqueConstraintError(err error) bool {
	if err == nil {
		return false
	}
	errStr := strings.ToLower(err.Error())
	return strings.Contains(errStr, "duplicate key") ||
		strings.Contains(errStr, "unique constraint") ||
		strings.Contains(errStr, "23505") ||
		strings.Contains(errStr, "unique constraint failed")
}

// isNotFound сообщает, указывает ли err на отсутствующую запись базы данных.
// Параметры:
// err — ошибка поиска в базе данных, сравниваемая с ошибкой GORM о ненайденной записи.
func isNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}
