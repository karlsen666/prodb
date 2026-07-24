// prodb - A terminal client for ProtonDB
// Copyright (C) 2026 R. Karlsen
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License version 2 only.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program. If not, see <https://www.gnu.org/licenses/>.

package main

import (
	"fmt"
	"os"

	"github.com/karlsen666/prodb/internal/api"
	"github.com/karlsen666/prodb/internal/arguments"
	"github.com/karlsen666/prodb/internal/display"
	"github.com/karlsen666/prodb/internal/utils"
)

func main() {
	var appID string
	const defaultReportLimit = 5

	// 0. Check for command-line arguments
	action, value, err := arguments.ParseArgs(os.Args)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	switch action {
	case arguments.ActionHelp:
		display.Help()
		return

	case arguments.ActionVersion:
		display.Version()
		return

	case arguments.ActionURL:
		display.URL(api.GetProtonDBURL(value))
		return

	case arguments.ActionSearch:
		results, err := utils.Search(value)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		display.SteamSearch(results)
		return

	case arguments.ActionFind:
		appID = value
	}

	// 1. Fetch Game Summary
	summary, err := utils.GetGameSummary(appID)
	if err != nil {
		fmt.Println(err)
		fmt.Println("\nMake sure the Game/AppID is correct!")
		os.Exit(1)
	}

	display.Summary(summary)

	// 2. Fetch PC Reports (Returns a Slice []GameReport)
	reports, err := utils.GetGameReports(appID)
	if err != nil {
		fmt.Println(err)
		fmt.Println("\nMake sure the Game/AppID is correct!")
		os.Exit(1)
	}

	totalReports := len(reports.Reports)
	if totalReports <= 0 {
		fmt.Println("No Reports Exist")
		return
	}

	limit := defaultReportLimit // default
	if totalReports < defaultReportLimit {
		limit = totalReports
	}

	fmt.Printf("\nFound %d PC reports\nPage: %d\n", totalReports, reports.Page)

	reportURL := api.GetProtonDBURL(appID)
	display.GameReports(reportURL, reports, limit)

}
