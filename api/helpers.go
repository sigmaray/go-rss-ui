// This file contains shared REST API helpers for request IDs, validation errors, and database errors.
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

// parseID reads a positive resource ID from the request path.
func parseID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid id"})
		return 0, false
	}
	return uint(id), true
}

// validationError writes a client error response for invalid request data.
// err is the validation failure to format in the HTTP 400 response.
func validationError(c *gin.Context, err error) {
	c.JSON(http.StatusBadRequest, ErrorResponse{Error: validation.FormatValidationErrors(err)})
}

// notFound writes a not-found response for the named resource.
// resource names the kind of record described by the not-found response.
func notFound(c *gin.Context, resource string) {
	c.JSON(http.StatusNotFound, ErrorResponse{Error: resource + " not found"})
}

// isUniqueConstraintError reports whether err represents a database uniqueness violation.
// Arguments:
// err is the database error checked for a duplicate or unique-key violation.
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

// isNotFound reports whether err represents a missing database record.
// Arguments:
// err is the database lookup error checked against GORM's not-found error.
func isNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}
