// This file provides interactive command-line operations for user accounts.
package commands

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"syscall"

	"go-rss-ui/app"
	"go-rss-ui/database"
	"go-rss-ui/models"
	"go-rss-ui/services"
	"go-rss-ui/validation"
	"golang.org/x/term"
	"gorm.io/gorm"
)

// CommandClearUsers removes all user accounts.
func CommandClearUsers() {
	rowsAffected, err := services.ClearUsers()
	if err != nil {
		app.Logger.Fatal().Err(err).Msg("Failed to clear users table")
	}

	app.Logger.Info().Int64("rows_affected", rowsAffected).Msg("Successfully cleared users table")
}

// CommandSeedUsers creates the default administrative account if needed.
func CommandSeedUsers() {
	SeedUsers()
}

// CommandCreateUser interactively creates a user account.
func CommandCreateUser() {
	input := validation.UserInputCreate{
		Username:        readLine("Login: "),
		Password:        readPassword("Password: "),
		PasswordConfirm: readPassword("Confirm password: "),
	}

	if err := validation.ValidateStruct(input); err != nil {
		app.Logger.Fatal().Msg(validation.FormatValidationErrors(err))
	}

	user, err := services.CreateUser(input.Username, input.Password)
	if err != nil {
		app.Logger.Fatal().Err(err).Msg("Failed to create user")
	}

	app.Logger.Info().Str("username", user.Username).Msg("User created successfully")
}

// CommandEditUser interactively changes a user's password.
func CommandEditUser() {
	database.Connect()
	username := readLine("Login: ")
	var user models.User
	if err := database.DB.Where("username = ?", username).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			fmt.Printf("User %q not found.\n", username)
			return
		}
		app.Logger.Fatal().Err(err).Msg("Failed to find user")
	}
	fmt.Printf("Found user: id=%d username=%s\n", user.ID, user.Username)

	password := readPassword("New password: ")
	confirm := readPassword("Confirm new password: ")
	input := validation.UserInputCreate{
		Username:        user.Username,
		Password:        password,
		PasswordConfirm: confirm,
	}
	if err := validation.ValidateStruct(input); err != nil {
		fmt.Printf("Password was not changed: %s\n", validation.FormatValidationErrors(err))
		return
	}
	user.Password = password
	if err := database.DB.Save(&user).Error; err != nil {
		app.Logger.Fatal().Err(err).Msg("Failed to update user password")
	}
	fmt.Printf("Updated password for user %q.\n", user.Username)
}

// CommandShowUsers prints the user accounts in the database.
func CommandShowUsers() {
	database.Connect()
	var users []models.User
	if err := database.DB.Order("id asc").Find(&users).Error; err != nil {
		app.Logger.Fatal().Err(err).Msg("Failed to fetch users")
	}
	if len(users) == 0 {
		fmt.Println("No users found.")
		return
	}
	fmt.Printf("%-8s %-32s %s\n", "ID", "Username", "Created At")
	for _, user := range users {
		fmt.Printf("%-8d %-32s %s\n", user.ID, user.Username, user.CreatedAt.Format("2006-01-02 15:04"))
	}
}

// readLine prints a prompt and reads one line from standard input.
// Arguments:
// prompt is the text displayed before reading input from the terminal.
func readLine(prompt string) string {
	fmt.Print(prompt)
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			app.Logger.Fatal().Err(err).Msg("Error reading input")
		}
		app.Logger.Fatal().Msg("No input provided")
	}
	return strings.TrimSpace(scanner.Text())
}

// readPassword prompts for a password without echoing the input.
// Arguments:
// prompt is the text displayed before reading input from the terminal.
func readPassword(prompt string) string {
	fmt.Print(prompt)
	password, err := term.ReadPassword(int(syscall.Stdin))
	fmt.Println()
	if err != nil {
		app.Logger.Fatal().Err(err).Msg("Error reading password")
	}
	return string(password)
}

// SeedUsers creates the default administrative account if it does not exist.
func SeedUsers() {
	result, err := services.EnsureAdminUser()
	if err != nil {
		app.Logger.Fatal().Err(err).Msg("Failed to ensure admin user")
	}

	if result.Created {
		app.Logger.Info().Msg("Admin user 'admin' created with password 'password'")
		return
	}

	app.Logger.Info().Msg("Admin user already exists")
}
