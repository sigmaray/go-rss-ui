// Этот файл обрабатывает страницы администратора и операции со списком, созданием, изменением и удалением пользователей.
package handlers

import (
	"log"
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"go-rss-ui/database"
	"go-rss-ui/models"
	"go-rss-ui/validation"
)

// AdminIndex перенаправляет администратора на страницу управления пользователями.
func AdminIndex(c *gin.Context) {
	c.Redirect(http.StatusFound, "/admin/users")
}

// UsersIndex отображает страницу управления пользователями с пагинацией.
func UsersIndex(c *gin.Context) {
	var users []models.User
	model := database.DB.Model(&models.User{}).Order("created_at DESC")
	page := database.Paginator.With(model).Request(c.Request).Response(&users)

	data := gin.H{
		"title": "User Management",
		"users": page.Items,
	}

	data = addPaginationData(data, page, "/admin/users", "users")

	// Проверить параметр ошибки запроса для обратной совместимости.
	if queryError := c.Query("error"); queryError != "" {
		if _, exists := c.Get("error"); !exists {
			data["error"] = queryError
		}
	}

	data = getTemplateData(c, data)
	c.HTML(http.StatusOK, "users/index.html", data)
}

// ShowCreateUserForm отображает форму создания пользователя.
func ShowCreateUserForm(c *gin.Context) {
	data := getTemplateData(c, gin.H{
		"title": "Create New User",
	})
	c.HTML(http.StatusOK, "users/create.html", data)
}

// ShowUser отображает страницу сведений об одном пользователе.
func ShowUser(c *gin.Context) {
	var user models.User
	if err := database.DB.First(&user, c.Param("id")).Error; err != nil {
		c.Redirect(http.StatusFound, "/admin/users?error=User+not+found")
		return
	}

	data := getTemplateData(c, gin.H{
		"title": "User Details",
		"user":  user,
	})
	c.HTML(http.StatusOK, "users/show.html", data)
}

// ShowEditUserForm отображает форму изменения пользователя.
func ShowEditUserForm(c *gin.Context) {
	id := c.Param("id")

	var user models.User
	if err := database.DB.First(&user, id).Error; err != nil {
		c.Redirect(http.StatusFound, "/admin/users?error=User+not+found")
		return
	}

	data := getTemplateData(c, gin.H{
		"title": "Edit User",
		"user":  user,
	})
	c.HTML(http.StatusOK, "users/edit.html", data)
}

// CreateUser проверяет данные и сохраняет новую учётную запись.
func CreateUser(c *gin.Context) {
	// Создать структуру входных данных из формы.
	input := validation.UserInput{
		Username: c.PostForm("username"),
		Password: c.PostForm("password"),
	}

	// Проверить входные данные с помощью validator/v10.
	if err := validation.ValidateStruct(input); err != nil {
		data := getTemplateData(c, gin.H{
			"title": "Create New User",
			"error": validation.FormatValidationErrors(err),
		})
		c.HTML(http.StatusBadRequest, "users/create.html", data)
		return
	}

	// Проверить, существует ли имя пользователя.
	var existingUser models.User
	if err := database.DB.Where("username = ?", input.Username).First(&existingUser).Error; err == nil {
		// Пользователь с таким именем уже существует.
		data := getTemplateData(c, gin.H{
			"title": "Create New User",
			"error": "Username already exists",
		})
		c.HTML(http.StatusBadRequest, "users/create.html", data)
		return
	}

	user := models.User{Username: input.Username, Password: input.Password}
	if err := database.DB.Create(&user).Error; err != nil {
		// Проверить, вызвана ли ошибка нарушением ограничения уникальности.
		if isUniqueConstraintError(err) {
			data := getTemplateData(c, gin.H{
				"title": "Create New User",
				"error": "Username already exists",
			})
			c.HTML(http.StatusBadRequest, "users/create.html", data)
			return
		}
		data := getTemplateData(c, gin.H{
			"title": "Create New User",
			"error": "Failed to create user: " + err.Error(),
		})
		c.HTML(http.StatusInternalServerError, "users/create.html", data)
		return
	}

	session := sessions.Default(c)
	addFlashSuccess(session, "User created successfully")
	if err := session.Save(); err != nil {
		log.Printf("Error saving session in CreateUser: %v", err)
	}
	c.Redirect(http.StatusFound, "/admin/users")
}

// EditUser проверяет и сохраняет изменения существующего пользователя.
func EditUser(c *gin.Context) {
	id := c.Param("id")
	username := c.PostForm("username")
	password := c.PostForm("password")

	var user models.User
	if err := database.DB.First(&user, id).Error; err != nil {
		data := getTemplateData(c, gin.H{
			"title": "Edit User",
			"error": "User not found",
			"user":  user,
		})
		c.HTML(http.StatusNotFound, "users/edit.html", data)
		return
	}

	// Если новое имя не указано, использовать текущее.
	usernameToValidate := username
	if usernameToValidate == "" {
		usernameToValidate = user.Username
	}

	// Создать структуру входных данных для проверки.
	input := validation.UserInputUpdate{
		Username: usernameToValidate,
		Password: password,
	}

	// Проверить входные данные с помощью validator/v10.
	if err := validation.ValidateStruct(input); err != nil {
		data := getTemplateData(c, gin.H{
			"title": "Edit User",
			"error": validation.FormatValidationErrors(err),
			"user":  user,
		})
		c.HTML(http.StatusBadRequest, "users/edit.html", data)
		return
	}

	if username != "" {
		// Проверить, не занято ли новое имя другим пользователем.
		var existingUser models.User
		if err := database.DB.Where("username = ? AND id != ?", username, id).First(&existingUser).Error; err == nil {
			data := getTemplateData(c, gin.H{
				"title": "Edit User",
				"error": "Username already exists",
				"user":  user,
			})
			c.HTML(http.StatusBadRequest, "users/edit.html", data)
			return
		}
		user.Username = username
	}
	if password != "" {
		user.Password = password
	}

	if err := database.DB.Save(&user).Error; err != nil {
		// Проверить, вызвана ли ошибка нарушением ограничения уникальности.
		if isUniqueConstraintError(err) {
			data := getTemplateData(c, gin.H{
				"title": "Edit User",
				"error": "Username already exists",
				"user":  user,
			})
			c.HTML(http.StatusBadRequest, "users/edit.html", data)
			return
		}
		data := getTemplateData(c, gin.H{
			"title": "Edit User",
			"error": "Failed to update user: " + err.Error(),
			"user":  user,
		})
		c.HTML(http.StatusInternalServerError, "users/edit.html", data)
		return
	}

	c.Redirect(http.StatusFound, "/admin/users")
}

// DeleteUser удаляет выбранную учётную запись пользователя.
func DeleteUser(c *gin.Context) {
	id := c.Param("id")
	session := sessions.Default(c)

	var user models.User
	if err := database.DB.First(&user, id).Error; err != nil {
		addFlashError(session, "User not found")
		saveSession(session)
		c.Redirect(http.StatusFound, "/admin/users")
		return
	}

	if err := database.DB.Unscoped().Delete(&user).Error; err != nil {
		addFlashError(session, "Failed to delete user: "+err.Error())
		saveSession(session)
		c.Redirect(http.StatusFound, "/admin/users")
		return
	}

	addFlashSuccess(session, "User deleted successfully")
	saveSession(session)
	c.Redirect(http.StatusFound, "/admin/users")
}
