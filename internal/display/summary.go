package display

import (
	"fmt"

	"github.com/karlsen666/prodb/internal/models"
)

// Summary displays the ProtonDB summary information for a game.
func Summary(summary models.GameSummary) {
	fmt.Println("Game Summary...")
	fmt.Println("Score:", summary.Score)
	fmt.Println("Tier:", summary.Tier)
	fmt.Println("Trending Tier:", summary.TrendingTier)
	fmt.Println("Total Reports:", summary.TotalReports)
}
