// Этот файл проверяет общие вспомогательные функции обработчиков для ошибок БД и пагинации.
package handlers

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestIsUniqueConstraintError проверяет распознавание ошибок уникальности базы данных.
// Параметры:
// t предоставляет проверки, хуки очистки и отчёты об ошибках теста.
func TestIsUniqueConstraintError(t *testing.T) {
	tests := []struct {
		name        string
		err         error
		expected    bool
		description string
	}{
		{
			name:        "nil error",
			err:         nil,
			expected:    false,
			description: "Should return false for nil error",
		},
		{
			name:        "duplicate key error",
			err:         errors.New("duplicate key value violates unique constraint"),
			expected:    true,
			description: "Should return true for duplicate key error",
		},
		{
			name:        "unique constraint error",
			err:         errors.New("UNIQUE constraint failed"),
			expected:    true,
			description: "Should return true for unique constraint error",
		},
		{
			name:        "PostgreSQL error code 23505",
			err:         errors.New("error code 23505: unique_violation"),
			expected:    true,
			description: "Should return true for PostgreSQL error code 23505",
		},
		{
			name:        "case insensitive matching",
			err:         errors.New("DUPLICATE KEY VALUE VIOLATES UNIQUE CONSTRAINT"),
			expected:    true,
			description: "Should match case-insensitively",
		},
		{
			name:        "other error",
			err:         errors.New("some other error"),
			expected:    false,
			description: "Should return false for other errors",
		},
		{
			name:        "connection error",
			err:         errors.New("connection refused"),
			expected:    false,
			description: "Should return false for connection errors",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isUniqueConstraintError(tt.err)
			assert.Equal(t, tt.expected, result, tt.description)
		})
	}
}

// TestGeneratePageNumbers проверяет диапазоны пагинации для разных положений страницы.
// Параметры:
// t предоставляет проверки, хуки очистки и отчёты об ошибках теста.
func TestGeneratePageNumbers(t *testing.T) {
	tests := []struct {
		name         string
		currentPage  int64
		totalPages   int64
		expectedLen  int
		description  string
		validateFunc func([]interface{}) bool
	}{
		{
			name:        "single page",
			currentPage: 1,
			totalPages:  1,
			expectedLen: 1,
			description: "Should return single page for totalPages=1",
			validateFunc: func(pages []interface{}) bool {
				return len(pages) == 1 && pages[0].(int64) == 1
			},
		},
		{
			name:        "few pages (all shown)",
			currentPage: 2,
			totalPages:  5,
			expectedLen: 5,
			description: "Should show all pages when totalPages <= 7",
			validateFunc: func(pages []interface{}) bool {
				return len(pages) == 5
			},
		},
		{
			name:        "exactly 7 pages",
			currentPage: 4,
			totalPages:  7,
			expectedLen: 7,
			description: "Should show all 7 pages",
			validateFunc: func(pages []interface{}) bool {
				return len(pages) == 7
			},
		},
		{
			name:        "many pages - current at start",
			currentPage: 1,
			totalPages:  20,
			expectedLen: 0, // Variable length, just check it's reasonable
			description: "Should show first pages with ellipsis",
			validateFunc: func(pages []interface{}) bool {
				// Должно начинаться с 1 и заканчиваться 20.
				firstPage := pages[0].(int64)
				lastPage := pages[len(pages)-1].(int64)
				return firstPage == 1 && lastPage == 20 && len(pages) >= 5
			},
		},
		{
			name:        "many pages - current in middle",
			currentPage: 10,
			totalPages:  20,
			expectedLen: 0, // Variable length
			description: "Should show pages around current with ellipsis",
			validateFunc: func(pages []interface{}) bool {
				// Должна содержать текущую страницу и иметь ожидаемую структуру.
				hasCurrent := false
				for _, p := range pages {
					if p == int64(10) {
						hasCurrent = true
					}
				}
				return hasCurrent && len(pages) >= 5
			},
		},
		{
			name:        "many pages - current at end",
			currentPage: 20,
			totalPages:  20,
			expectedLen: 0, // Variable length
			description: "Should show last pages with ellipsis",
			validateFunc: func(pages []interface{}) bool {
				// Должно заканчиваться 20.
				lastPage := pages[len(pages)-1].(int64)
				return lastPage == 20 && len(pages) >= 5
			},
		},
		{
			name:        "zero total pages",
			currentPage: 1,
			totalPages:  0,
			expectedLen: 0,
			description: "Should return empty slice for zero total pages",
			validateFunc: func(pages []interface{}) bool {
				return len(pages) == 0
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generatePageNumbers(tt.currentPage, tt.totalPages)

			if tt.expectedLen > 0 {
				assert.Equal(t, tt.expectedLen, len(result), tt.description)
			} else if tt.totalPages > 0 {
				// Для переменной длины проверить, что результат выглядит разумно.
				assert.Greater(t, len(result), 0, "Should return at least one page")
			}

			if tt.validateFunc != nil {
				assert.True(t, tt.validateFunc(result), "Custom validation failed for: "+tt.description)
			}

			// Дополнительная проверка: убедиться, что номера всех страниц допустимы.
			for i, page := range result {
				if pageNum, ok := page.(int64); ok {
					if pageNum != -1 { // -1 is ellipsis marker
						assert.GreaterOrEqual(t, pageNum, int64(1), "Page number should be >= 1 at index %d", i)
						assert.LessOrEqual(t, pageNum, tt.totalPages, "Page number should be <= totalPages at index %d", i)
					}
				}
			}
		})
	}
}
