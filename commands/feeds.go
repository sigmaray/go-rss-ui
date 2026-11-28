// Этот файл содержит команды CLI для добавления, загрузки, включения и отключения лент.
package commands

import (
	"go-rss-ui/app"
	"go-rss-ui/services"
)

// SeedFeedsResult содержит сводку добавления RSS-лент.
type SeedFeedsResult = services.SeedFeedsResult

// CommandSeedFeeds добавляет RSS-ленты приложения по умолчанию.
func CommandSeedFeeds() {
	result := SeedFeeds()
	app.Logger.Info().
		Int("created", result.Created).
		Int("existed", result.Existed).
		Int("errors", result.Errors).
		Msg("Seeded feeds")
}

// GetDefaultFeeds возвращает URL RSS-лент по умолчанию.
func GetDefaultFeeds() []string {
	return services.DefaultFeedURLs()
}

// SeedFeeds добавляет RSS-ленты по умолчанию и возвращает сводку.
func SeedFeeds() SeedFeedsResult {
	return services.SeedFeeds()
}

// SeedFeedsWithURLs добавляет переданные RSS-ленты и возвращает сводку.
// Параметры:
// feedURLs содержит URL источников для добавления в базу данных.
func SeedFeedsWithURLs(feedURLs []string) SeedFeedsResult {
	return services.SeedFeedsWithURLs(feedURLs)
}

// CommandFetchFeeds загружает содержимое всех подходящих RSS-лент.
func CommandFetchFeeds() {
	app.Logger.Info().Msg("Starting feed fetch...")
	itemsCreated, itemsUpdated, errorsCount := services.ProcessAllFeeds()
	app.Logger.Info().
		Int("items_created", itemsCreated).
		Int("items_updated", itemsUpdated).
		Int("errors", errorsCount).
		Msg("Feed fetch completed")
}

// CommandDisableAllFeeds отключает все ленты.
func CommandDisableAllFeeds() {
	setAllFeedsActive(false)
}

// CommandEnableAllFeeds включает все ленты.
func CommandEnableAllFeeds() {
	setAllFeedsActive(true)
}

// setAllFeedsActive задаёт требуемое состояние активности для всех лент.
// Параметры:
// active — устанавливаемое состояние: true включает ленты, false отключает их.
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
