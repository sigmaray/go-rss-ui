// This file defines the database models for users, feeds, feed items, and application settings.
package models

import (
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// User represents an account that can sign in to the application.
type User struct {
	gorm.Model
	Username string `gorm:"uniqueIndex;not null"`
	Password string
}

// BeforeSave is a GORM hook to hash password before saving
// Receiver user is the account being saved and whose password may need hashing.
// Arguments:
// tx is the GORM transaction used to persist the model and its password hash.
func (user *User) BeforeSave(tx *gorm.DB) error {
	// Skip hashing if password is empty
	if len(user.Password) == 0 {
		return nil
	}

	// Check if password is already a bcrypt hash
	// Bcrypt hashes start with $2a$, $2b$, or $2y$ and are 60 characters long
	isHashed := len(user.Password) == 60 &&
		len(user.Password) >= 4 &&
		user.Password[0] == '$' &&
		user.Password[1] == '2' &&
		(user.Password[2] == 'a' || user.Password[2] == 'b' || user.Password[2] == 'y') &&
		user.Password[3] == '$'

	// Only hash if password is not already hashed
	// This prevents double-hashing when updating users without changing password
	if !isHashed {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		user.Password = string(hashedPassword)
	}
	return nil
}

// CheckPassword compares a plaintext password with the user's hashed password
// Receiver user is the account whose stored password hash is checked.
// Arguments:
// password is the plaintext credential to compare with the stored hash.
func (user *User) CheckPassword(password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	return err == nil
}

// Feed represents a subscribed RSS or Atom feed and its fetch settings.
type Feed struct {
	gorm.Model
	URL                       string `gorm:"uniqueIndex;not null"`
	Active                    bool   `gorm:"not null;default:true"`
	CheckIntervalSeconds      *int
	Title                     string
	Description               string
	LastSuccessfullyFetchedAt *time.Time
	LastError                 string `gorm:"type:text"`
	LastErrorAt               *time.Time
	Items                     []Item `gorm:"foreignKey:FeedID;constraint:OnDelete:CASCADE;"`
}

const MaxFeedCheckIntervalSeconds = 2_147_483_647

// Item represents an article or entry imported from a feed.
type Item struct {
	gorm.Model
	FeedID      uint `gorm:"not null;index"`
	Title       string
	Link        string
	Description string `gorm:"type:text"`
	Content     string `gorm:"type:text"`
	Author      string
	PublishedAt *time.Time
	GUID        string `gorm:"index"` // Unique identifier from feed
	Feed        Feed   `gorm:"foreignKey:FeedID"`
}

// AppSettings stores a named application setting and its value.
type AppSettings struct {
	ID                       uint `gorm:"primaryKey"`
	FeedFetchIntervalSeconds int  `gorm:"not null;default:60"`
	CreatedAt                time.Time
	UpdatedAt                time.Time
}
