package display

import (
	"fmt"

	"github.com/karlsen666/prodb/internal/models"
)

// SteamSearch displays Steam applications returned from a search query.
func SteamSearch(results []models.SearchResult) {
	fmt.Println("Search for Games AppID...")
	for _, game := range results {
		fmt.Printf("%s (AppID) = %s\n", game.Name, game.AppID)
	}
}
