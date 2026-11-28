// Этот файл задаёт правила проверки запросов и очищает HTML, полученный из лент.
package validation

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"unicode"

	"github.com/go-playground/validator/v10"
	"github.com/microcosm-cc/bluemonday"
)

var (
	validate      *validator.Validate
	htmlSanitizer *bluemonday.Policy
)

// init регистрирует пользовательские правила проверки имени и URL.
func init() {
	validate = validator.New()

	// Зарегистрировать пользовательские валидаторы.
	if err := validate.RegisterValidation("username", validateUsername); err != nil {
		panic(fmt.Sprintf("Failed to register username validator: %v", err))
	}
	// validate.RegisterValidation("password_strength", validatePasswordStrength)
	if err := validate.RegisterValidation("http_url", validateHTTPURL); err != nil {
		panic(fmt.Sprintf("Failed to register http_url validator: %v", err))
	}

	// Инициализировать очиститель HTML с политикой UGC (пользовательский контент).
	// Эта политика сохраняет безопасные HTML-теги и удаляет опасные.
	htmlSanitizer = bluemonday.UGCPolicy()
}

// UserInput содержит данные пользователя для создания или изменения.
// UserInput содержит общие поля запросов создания и обновления пользователя.
type UserInput struct {
	Username string `validate:"required,username,min=3,max=50" json:"username"`
	// Password string `validate:"required,password_strength,min=8,max=128" json:"password"`
	Password string `validate:"required,min=8,max=128" json:"password"`
}

// UserInputCreate содержит данные создания пользователя с подтверждением пароля.
// UserInputCreate содержит и проверяет обязательные поля для создания пользователя.
type UserInputCreate struct {
	Username        string `validate:"required,username,min=3,max=50" json:"username"`
	Password        string `validate:"required,min=8,max=128" json:"password"`
	PasswordConfirm string `validate:"required,eqfield=Password" json:"password_confirm"`
}

// UserInputUpdate содержит данные изменения пользователя (пароль необязателен).
// UserInputUpdate содержит необязательные поля пользователя, которые можно изменить.
type UserInputUpdate struct {
	Username string `validate:"required,username,min=3,max=50" json:"username"`
	// Password string `validate:"omitempty,password_strength,min=8,max=128" json:"password"`
	Password string `validate:"omitempty,min=8,max=128" json:"password"`
}

// FeedInput содержит входные данные для создания ленты.
// FeedInput содержит и проверяет поля для создания или изменения ленты.
type FeedInput struct {
	URL string `validate:"required,http_url" json:"url"`
}

// validateUsername — пользовательский валидатор имени пользователя.
// Правила: латинские буквы, цифры, подчёркивание и дефис; первый символ — буква или цифра.
// validateUsername проверяет допустимые символы и длину имени пользователя.
// Параметры:
// fl содержит значение поля и контекст проверки для пользовательского правила.
func validateUsername(fl validator.FieldLevel) bool {
	username := fl.Field().String()
	if username == "" {
		return false
	}

	// Проверить, начинается ли значение с буквы или цифры.
	firstChar := rune(username[0])
	if !unicode.IsLetter(firstChar) && !unicode.IsNumber(firstChar) {
		return false
	}

	// Проверить, содержит ли значение только допустимые символы.
	usernameRegex := regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
	return usernameRegex.MatchString(username)
}

// // validatePasswordStrength — пользовательский валидатор пароля.
// // Правило: пароль должен содержать хотя бы одну букву и одну цифру.
// func validatePasswordStrength(fl validator.FieldLevel) bool {
// 	password := fl.Field().String()
// 	if password == "" {
// 		return false
// 	}
//
// 	hasLetter := false
// 	hasNumber := false
//
// 	for _, char := range password {
// 		if unicode.IsLetter(char) {
// 			hasLetter = true
// 		}
// 		if unicode.IsNumber(char) {
// 			hasNumber = true
// 		}
// 	}
//
// 	return hasLetter && hasNumber
// }

// validateHTTPURL — пользовательский валидатор URL.
// Правило: URL должен быть корректным и использовать протокол http или https.
// validateHTTPURL принимает только корректные URL с HTTP или HTTPS.
// Параметры:
// fl содержит значение поля и контекст проверки для пользовательского правила.
func validateHTTPURL(fl validator.FieldLevel) bool {
	urlString := strings.TrimSpace(fl.Field().String())
	if urlString == "" {
		return false
	}

	parsedURL, err := url.Parse(urlString)
	if err != nil {
		return false
	}

	// Проверить, что схема — http или https.
	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return false
	}

	// Проверить наличие хоста.
	if parsedURL.Host == "" {
		return false
	}

	return true
}

// ValidateStruct проверяет структуру с помощью validator/v10.
// ValidateStruct проверяет значение запроса зарегистрированными правилами.
// Параметры:
// s — значение для проверки по зарегистрированным правилам структуры.
func ValidateStruct(s interface{}) error {
	return validate.Struct(s)
}

// FormatValidationErrors преобразует ошибки валидации в понятное сообщение.
// Параметры:
// err — ошибка валидации, нарушения по полям которой преобразуются в понятный текст.
func FormatValidationErrors(err error) string {
	if err == nil {
		return ""
	}

	validationErrors, ok := err.(validator.ValidationErrors)
	if !ok {
		return err.Error()
	}

	var messages []string
	for _, fieldError := range validationErrors {
		field := fieldError.Field()
		tag := fieldError.Tag()

		var message string
		switch tag {
		case "required":
			message = fmt.Sprintf("%s is required", field)
		case "min":
			message = fmt.Sprintf("%s must be at least %s characters long", field, fieldError.Param())
		case "max":
			message = fmt.Sprintf("%s must be at most %s characters long", field, fieldError.Param())
		case "username":
			message = fmt.Sprintf("%s can only contain letters, numbers, underscores, and hyphens, and must start with a letter or number", field)
		case "eqfield":
			message = fmt.Sprintf("%s must match %s", field, fieldError.Param())
		// case "password_strength":
		// 	message = fmt.Sprintf("%s must contain at least one letter and one number", field)
		case "http_url":
			message = fmt.Sprintf("%s must be a valid URL with http or https protocol", field)
		case "omitempty":
			// Пропустить поле, если оно пустое (для необязательных полей).
			continue
		default:
			message = fmt.Sprintf("%s is invalid", field)
		}
		messages = append(messages, message)
	}

	return strings.Join(messages, "; ")
}

// SanitizeHTML очищает HTML-содержимое с помощью библиотеки bluemonday.
// Используется политика UGC (пользовательский контент), сохраняющая безопасные HTML-теги
// и удаляющая опасные элементы: script, iframe, object, embed и другие.
// SanitizeHTML удаляет небезопасную разметку, сохраняя разрешённое содержимое ленты.
// Параметры:
// html содержит разметку, которую нужно очистить перед отображением.
func SanitizeHTML(html string) string {
	if html == "" {
		return ""
	}

	// Использовать bluemonday UGCPolicy для очистки HTML.
	// Эта политика:
	// - Удаляет теги script, style, iframe, object и embed.
	// - Удаляет обработчики событий (onclick, onerror и другие).
	// - Удаляет протокол javascript: из href/src.
	// - Разрешает безопасные HTML-теги, например p, div, a и img.
	return htmlSanitizer.Sanitize(html)
}
