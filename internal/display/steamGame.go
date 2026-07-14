package display

import (
	"fmt"

	"github.com/karlsen666/prodb/internal/models"
)

func SteamGameDetails(apiResponse map[string]models.SteamAPIResponse, appID string) {
	// Steam API wraps result in AppID key
	if data, ok := apiResponse[appID]; ok {
		if data.Success {
			fmt.Println("Game:", data.Data.GameTitle)
			fmt.Println("Type:", data.Data.AppType)
			fmt.Println("AppID:", data.Data.SteamAppID)
		} else {
			fmt.Println("   Error: API returned success=false")
		}
	} else {
		fmt.Println("   Error: AppID not found in response")
	}
}
