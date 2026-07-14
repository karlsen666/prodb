package display

import (
	"fmt"

	"github.com/karlsen666/prodb/internal/models"
)

func Summary(apiResponse models.GameSummary) {
	fmt.Println("Score:", apiResponse.Score)
	fmt.Println("Tier:", apiResponse.Tier)
	fmt.Println("Trending Tier:", apiResponse.TrendingTier)
	fmt.Println("Total Reports:", apiResponse.TotalReports)
}
