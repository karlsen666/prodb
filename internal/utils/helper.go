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

package utils

import (
	"fmt"
	"strconv"

	"github.com/karlsen666/prodb/internal/api"
	"github.com/karlsen666/prodb/internal/models"
)

// PrintIfSet prints a label and value only when the value is not empty.
// Empty values are skipped.
func PrintIfSet(label, value string) {
	if value != "" {
		fmt.Printf("%s: %s\n", label, value)
	}
}

// Search searches the Steam Community application database for games matching
// the provided title.
//
// It returns a slice of matching Steam applications containing their AppIDs
// and titles.
func Search(gameTitle string) ([]models.SearchResult, error) {
	var results []models.SearchResult
	err := api.FetchAPIData(api.EndpointSearch, gameTitle, &results)
	if err != nil {
		return nil, fmt.Errorf("steamcommunity search error: %w", err)
	}

	return results, nil
}

// getCounts retrieves the global ProtonDB report counters.
//
// These counters are required when generating report file identifiers.
func getCounts() (models.ProtonDBCounts, error) {
	var counts models.ProtonDBCounts
	err := api.FetchAPIData(api.EndpointCounts, "", &counts)
	if err != nil {
		return models.ProtonDBCounts{}, fmt.Errorf("counts error: %w", err)
	}

	return counts, nil
}

// GetGameSummary retrieves the ProtonDB report summary for the specified Steam AppID.
func GetGameSummary(appID string) (models.GameSummary, error) {
	var summary models.GameSummary
	err := api.FetchAPIData(api.EndpointSummary, appID, &summary)
	if err != nil {
		return models.GameSummary{}, fmt.Errorf("summary error: %w", err)
	}

	return summary, nil
}

// GetGameReports retrieves ProtonDB reports for a Steam AppID.
//
// ProtonDB stores report data using generated file identifiers rather than
// Steam AppIDs directly. This function generates the required identifier using
// ProtonDB counters before requesting the report data.
func GetGameReports(appID string) (models.GameAPIResponse, error) {
	const defaultPage = 1
	var reports models.GameAPIResponse

	appIDint, err := strconv.ParseInt(appID, 10, 64)
	if err != nil {
		return models.GameAPIResponse{}, fmt.Errorf("could not convert appid into int64: %w", err)
	}

	// ProtonDB report identifiers depend on the current global counters.
	counts, err := getCounts()
	if err != nil {
		return models.GameAPIResponse{}, err
	}

	fileID := GenerateReportFileID(appIDint, counts, defaultPage)
	err = api.FetchAPIData(api.EndpointReportsPC, fileID, &reports)
	if err != nil {
		return models.GameAPIResponse{}, fmt.Errorf("reports error: %w", err)
	}

	return reports, nil
}
