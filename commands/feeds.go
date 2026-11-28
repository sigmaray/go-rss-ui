// This file provides command-line operations for seeding, fetching, and enabling or disabling feeds.
package commands

import (
	"go-rss-ui/app"
	"go-rss-ui/services"
)

// SeedFeedsResult summarizes the outcome of seeding RSS feeds.
type SeedFeedsResult = services.SeedFeedsResult

// CommandSeedFeeds inserts the application's default RSS feeds.
func CommandSeedFeeds() {
	result := SeedFeeds()
	app.Logger.Info().
		Int("created", result.Created).
		Int("existed", result.Existed).
		Int("errors", result.Errors).
		Msg("Seeded feeds")
}

// GetDefaultFeeds returns the default RSS feed URLs.
func GetDefaultFeeds() []string {
	return services.DefaultFeedURLs()
}

// SeedFeeds inserts the default RSS feeds and returns a summary.
func SeedFeeds() SeedFeedsResult {
	return services.SeedFeeds()
}

// SeedFeedsWithURLs inserts the supplied RSS feeds and returns a summary.
// Arguments:
// feedURLs contains the source URLs to add to the database.
func SeedFeedsWithURLs(feedURLs []string) SeedFeedsResult {
	return services.SeedFeedsWithURLs(feedURLs)
}

// CommandFetchFeeds fetches content from all eligible RSS feeds.
func CommandFetchFeeds() {
	app.Logger.Info().Msg("Starting feed fetch...")
	itemsCreated, itemsUpdated, errorsCount := services.ProcessAllFeeds()
	app.Logger.Info().
		Int("items_created", itemsCreated).
		Int("items_updated", itemsUpdated).
		Int("errors", errorsCount).
		Msg("Feed fetch completed")
}

// CommandDisableAllFeeds marks every feed as inactive.
func CommandDisableAllFeeds() {
	setAllFeedsActive(false)
}

// CommandEnableAllFeeds marks every feed as active.
func CommandEnableAllFeeds() {
	setAllFeedsActive(true)
}

// setAllFeedsActive applies the requested active state to every feed.
// Arguments:
// active is the state to apply: true enables feeds and false disables them.
func setAllFeedsActive(active bool) {
	count, err := services.SetAllFeedsActive(active)
	if err != nil {
		app.Logger.Fatal().Err(err).Msg("Failed to update feed active status")
	}

	state := "inactive"
	if active {
		state = "active"
	}
	app.Logger.Info().Int64("feeds_updated", count).Str("active_status", state).Msg("Updated feed active status")
}
