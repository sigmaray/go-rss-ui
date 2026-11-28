// This file defines JSON request and response types and maps database models to API responses.
package api

import (
	"time"

	"go-rss-ui/models"
)

// ErrorResponse is the JSON shape used for API errors.
type ErrorResponse struct {
	Error string `json:"error" example:"resource not found"`
}

// LoginRequest contains the credentials submitted to the login endpoint.
type LoginRequest struct {
	Username string `json:"username" binding:"required" example:"admin"`
	Password string `json:"password" binding:"required" example:"password"`
}

// MessageResponse contains a human-readable API status message.
type MessageResponse struct {
	Message string `json:"message" example:"logged out"`
}

// UserResponse exposes a user account without its password hash.
type UserResponse struct {
	ID        uint      `json:"id" example:"1"`
	Username  string    `json:"username" example:"admin"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// FeedResponse exposes an RSS feed and its fetch status.
type FeedResponse struct {
	ID                        uint       `json:"id" example:"1"`
	URL                       string     `json:"url" example:"https://example.com/feed.xml"`
	Title                     string     `json:"title" example:"Example Feed"`
	Description               string     `json:"description"`
	LastSuccessfullyFetchedAt *time.Time `json:"last_successfully_fetched_at"`
	LastError                 string     `json:"last_error"`
	LastErrorAt               *time.Time `json:"last_error_at"`
	CreatedAt                 time.Time  `json:"created_at"`
	UpdatedAt                 time.Time  `json:"updated_at"`
}

// ItemResponse exposes a feed item and optionally its parent feed.
type ItemResponse struct {
	ID          uint         `json:"id" example:"1"`
	FeedID      uint         `json:"feed_id" example:"1"`
	Title       string       `json:"title" example:"Article title"`
	Link        string       `json:"link" example:"https://example.com/article"`
	Description string       `json:"description"`
	Content     string       `json:"content"`
	Author      string       `json:"author"`
	PublishedAt *time.Time   `json:"published_at"`
	GUID        string       `json:"guid"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
	Feed        *FeedSummary `json:"feed,omitempty"`
}

// FeedSummary contains the feed fields embedded in an item response.
type FeedSummary struct {
	ID    uint   `json:"id" example:"1"`
	URL   string `json:"url" example:"https://example.com/feed.xml"`
	Title string `json:"title" example:"Example Feed"`
}

// PaginatedUsersResponse contains a page of users and pagination metadata.
type PaginatedUsersResponse struct {
	Page       int64          `json:"page" example:"1"`
	TotalPages int64          `json:"total_pages" example:"1"`
	Total      int64          `json:"total" example:"1"`
	Items      []UserResponse `json:"items"`
}

// PaginatedFeedsResponse contains a page of feeds and pagination metadata.
type PaginatedFeedsResponse struct {
	Page       int64          `json:"page" example:"1"`
	TotalPages int64          `json:"total_pages" example:"1"`
	Total      int64          `json:"total" example:"1"`
	Items      []FeedResponse `json:"items"`
}

// PaginatedItemsResponse contains a page of items and pagination metadata.
type PaginatedItemsResponse struct {
	Page       int64          `json:"page" example:"1"`
	TotalPages int64          `json:"total_pages" example:"1"`
	Total      int64          `json:"total" example:"1"`
	Items      []ItemResponse `json:"items"`
}

// FetchFeedResponse reports the result of manually fetching a feed.
type FetchFeedResponse struct {
	ItemsCreated int `json:"items_created" example:"5"`
	ItemsUpdated int `json:"items_updated" example:"2"`
}

// toUserResponse maps a database user to its public API representation.
// Arguments:
// user is the database account whose public fields are copied into the API response.
func toUserResponse(user models.User) UserResponse {
	return UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}

// toFeedResponse maps a database feed to its API representation.
// Arguments:
// feed is the database feed whose fields are copied into the API response.
func toFeedResponse(feed models.Feed) FeedResponse {
	return FeedResponse{
		ID:                        feed.ID,
		URL:                       feed.URL,
		Title:                     feed.Title,
		Description:               feed.Description,
		LastSuccessfullyFetchedAt: feed.LastSuccessfullyFetchedAt,
		LastError:                 feed.LastError,
		LastErrorAt:               feed.LastErrorAt,
		CreatedAt:                 feed.CreatedAt,
		UpdatedAt:                 feed.UpdatedAt,
	}
}

// toItemResponse maps a database item to its API representation.
// Arguments:
// item is the database entry whose fields are copied into the API response.
// includeFeed controls whether the parent feed summary is included in the item response.
func toItemResponse(item models.Item, includeFeed bool) ItemResponse {
	resp := ItemResponse{
		ID:          item.ID,
		FeedID:      item.FeedID,
		Title:       item.Title,
		Link:        item.Link,
		Description: item.Description,
		Content:     item.Content,
		Author:      item.Author,
		PublishedAt: item.PublishedAt,
		GUID:        item.GUID,
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
	}
	if includeFeed && item.Feed.ID != 0 {
		resp.Feed = &FeedSummary{
			ID:    item.Feed.ID,
			URL:   item.Feed.URL,
			Title: item.Feed.Title,
		}
	}
	return resp
}
