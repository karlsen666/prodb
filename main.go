package main

import (
	"fmt"
	"strconv"

	"github.com/karlsen666/prodb/internal/api"
	"github.com/karlsen666/prodb/internal/display"
	"github.com/karlsen666/prodb/internal/models"
	"github.com/karlsen666/prodb/internal/utils"
)

// func main() {
// 	fmt.Println("Prodb will show data for game from protondb.com page")
// }

func main() {
	appID := "3159330" // Assassin's Creed Shadows

	fmt.Printf("Fetching data for App ID: %s\n\n", appID)

	// 1. Fetch Steam Details
	// Note: Steam API returns map[string]SteamRoot, so you might need a map[string]YourStruct
	fmt.Println("1. Fetching Steam App Details...")

	var steamResp map[string]models.SteamAPIResponse
	err := api.FetchProtonData(api.EndpointSteamDetails, appID, &steamResp)
	if err != nil {
		fmt.Println("Steam Error:", err)
	}

	display.SteamGameDetails(steamResp, appID)

	// 2. Fetch Summary
	fmt.Println("\n2. Fetching Game Summary...")
	var summary models.GameSummary
	err = api.FetchProtonData(api.EndpointSummary, appID, &summary)
	if err != nil {
		fmt.Println("Summary Error:", err)
	}

	display.Summary(summary)

	// 3. Fetch Counts (No AppID needed, pass empty string)
	fmt.Println("\n3. Fetching Global Counts...")
	var counts models.ProtonDBCounts
	err = api.FetchProtonData(api.EndpointCounts, "", &counts)
	if err != nil {
		fmt.Println("Counts Error:", err)
	}

	display.Counts(counts)

	// 3. Fetch PC Reports (Returns a Slice []GameReport)
	fmt.Println("\n4. Fetching Game Reports...")
	var reports models.GameAPIResponse

	appIDint, err := strconv.ParseInt(appID, 10, 64)
	if err != nil {
		fmt.Printf("Error: Could not convert to int64\n%v", err)
		return
	}
	fileID := utils.GenerateReportFileID(appIDint, counts, 1)
	err = api.FetchProtonData(api.EndpointReportsPC, fileID, &reports)
	if err != nil {
		fmt.Println("Reports Error:", err)
	}

	totalReports := len(reports.Reports)
	limit := 5 // default

	if totalReports <= 0 {
		fmt.Println("No Reports Exist")
	}

	if totalReports < 5 {
		limit = totalReports
	}

	fmt.Printf("Found %d PC reports\nPage: %d\n", totalReports, reports.Page)
	display.GameReports(reports, limit)

}
