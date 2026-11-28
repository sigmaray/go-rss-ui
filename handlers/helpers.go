// Этот файл содержит общие вспомогательные функции обработчиков для шаблонов, пагинации, сессий и flash-сообщений.
package handlers

import (
	"log"
	"reflect"
	"strings"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

// getTemplateData собирает данные шаблона из контекста (авторизация, flash-сообщения, режим CYPRESS).
// data содержит данные страницы, дополняемые сведениями об авторизации, flash-сообщениями и путём.
func getTemplateData(c *gin.Context, data gin.H) gin.H {
	if data == nil {
		data = gin.H{}
	}

	// Добавить сведения об авторизации.
	if isAuth, exists := c.Get("isAuthenticated"); exists {
		data["isAuthenticated"] = isAuth
	}
	if username, exists := c.Get("username"); exists {
		data["username"] = username
	}

	// Добавить flash-сообщения.
	if success, exists := c.Get("success"); exists {
		data["success"] = success
	}
	if error, exists := c.Get("error"); exists {
		data["error"] = error
	}

	// Добавить сведения о режиме CYPRESS.
	if isCypressMode, exists := c.Get("isCypressMode"); exists {
		data["isCypressMode"] = isCypressMode
	}

	// Добавить текущий путь для выделения активного пункта меню.
	data["currentPath"] = c.Request.URL.Path

	return data
}

// addPaginationData добавляет в карту данные пагинации (page, pages, prevPage, nextPage).
// Извлекает поля Page и TotalPages объекта страницы с помощью рефлексии.
// Параметры:
// data — карта шаблона, дополняемая значениями пагинации и ссылками.
// page содержит состояние пагинации для вычисления ссылок на страницы.
// baseURL — префикс URL для построения ссылок на текущую страницу результатов.
// entityName — название записей в ссылках пагинации.
func addPaginationData(data gin.H, page interface{}, baseURL, entityName string) gin.H {
	if data == nil {
		data = gin.H{}
	}

	// Использовать рефлексию для доступа к полям Page и TotalPages.
	v := reflect.ValueOf(page)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	if v.Kind() != reflect.Struct {
		// Если значение не является структурой, просто добавить объект страницы.
		data["page"] = page
		return data
	}

	// Получить поле Page.
	pageField := v.FieldByName("Page")
	totalPagesField := v.FieldByName("TotalPages")

	if !pageField.IsValid() || !totalPagesField.IsValid() {
		// Если полей нет, просто добавить объект страницы.
		data["page"] = page
		return data
	}

	// Преобразовать в int64.
	var pageNum, totalPages int64
	if pageField.Kind() == reflect.Int64 {
		pageNum = pageField.Int()
	} else if pageField.Kind() == reflect.Int {
		pageNum = int64(pageField.Int())
	}

	if totalPagesField.Kind() == reflect.Int64 {
		totalPages = totalPagesField.Int()
	} else if totalPagesField.Kind() == reflect.Int {
		totalPages = int64(totalPagesField.Int())
	}

	// Убедиться, что номер страницы не меньше 1.
	if pageNum < 1 {
		pageNum = 1
	}

	prevPage := pageNum - 1
	if prevPage < 1 {
		prevPage = 0 // 0 means no previous page
	}

	nextPage := pageNum + 1
	if nextPage > totalPages {
		nextPage = 0 // 0 means no next page
	}

	data["page"] = page
	data["pages"] = generatePageNumbers(pageNum, totalPages)
	data["prevPage"] = prevPage
	data["nextPage"] = nextPage
	data["paginationBaseURL"] = baseURL
	data["paginationEntityName"] = entityName

	return data
}

// Вспомогательные функции flash-сообщений используют простые строки вместо карт.
// Параметры:
// session — сессия пользователя для чтения и сохранения flash-сообщений.
// message — понятный пользователю текст состояния для сохранения или отображения.
func addFlashSuccess(session sessions.Session, message string) {
	session.AddFlash("success:" + message)
}

// addFlashError сохраняет сообщение об ошибке для показа после перенаправления.
// Параметры:
// session — сессия пользователя для чтения и сохранения flash-сообщений.
// message — понятный пользователю текст состояния для сохранения или отображения.
func addFlashError(session sessions.Session, message string) {
	session.AddFlash("error:" + message)
}

// getFlashMessages читает и удаляет из сессии сообщения об успехе и ошибке.
// Параметры:
// session — сессия пользователя для чтения и сохранения flash-сообщений.
func getFlashMessages(session sessions.Session) (successMsg, errorMsg string) {
	flashes := session.Flashes()
	for _, flash := range flashes {
		if flashStr, ok := flash.(string); ok {
			if len(flashStr) > 8 && flashStr[:8] == "success:" {
				successMsg = flashStr[8:]
			} else if len(flashStr) > 6 && flashStr[:6] == "error:" {
				errorMsg = flashStr[6:]
			}
		}
	}
	return successMsg, errorMsg
}

// isUniqueConstraintError проверяет, является ли ошибка нарушением ограничения уникальности.
// Параметры:
// err — ошибка базы данных, проверяемая на дубликат или нарушение уникального ключа.
func isUniqueConstraintError(err error) bool {
	if err == nil {
		return false
	}
	errStr := strings.ToLower(err.Error())
	// Проверить нарушение ограничения уникальности PostgreSQL.
	// Код ошибки PostgreSQL 23505 означает "unique_violation".
	return strings.Contains(errStr, "duplicate key") ||
		strings.Contains(errStr, "unique constraint") ||
		strings.Contains(errStr, "23505") ||
		strings.Contains(errStr, "unique constraint failed")
}

// generatePageNumbers формирует список номеров страниц для пагинации.
// Возвращает список, где -1 обозначает многоточие.
// Параметры:
// currentPage — номер отображаемой страницы.
// totalPages — общее число страниц для текущей выборки.
func generatePageNumbers(currentPage, totalPages int64) []interface{} {
	var pages []interface{}
	if totalPages <= 7 {
		// Показать все страницы, если их не больше семи.
		for i := int64(1); i <= totalPages; i++ {
			pages = append(pages, i)
		}
	} else {
		// Показать первую страницу.
		pages = append(pages, int64(1))

		// Вычислить начало и конец диапазона.
		start := currentPage - 2
		if start < 2 {
			start = 2
		}
		end := currentPage + 2
		if end > totalPages-1 {
			end = totalPages - 1
		}

		// При необходимости добавить многоточие.
		if start > 2 {
			pages = append(pages, int64(-1)) // -1 means ellipsis
		}

		// Добавить страницы вокруг текущей.
		for i := start; i <= end; i++ {
			pages = append(pages, i)
		}

		// При необходимости добавить многоточие.
		if end < totalPages-1 {
			pages = append(pages, int64(-1)) // -1 means ellipsis
		}

		// Показать последнюю страницу.
		pages = append(pages, totalPages)
	}
	return pages
}

// saveSession сохраняет изменения сессии и записывает ошибки хранилища в журнал.
// Параметры:
// session — сессия пользователя для чтения и сохранения flash-сообщений.
func saveSession(session sessions.Session) {
	if err := session.Save(); err != nil {
		log.Printf("Error saving session: %v", err)
	}
}
