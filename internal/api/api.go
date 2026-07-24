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

package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const (
	baseURL        = "https://www.protondb.com"
	steamURL       = "https://steamcommunity.com"
	requestTimeout = 10 * time.Second
)

// protonClient is the HTTP client used for ProtonDB and Steam requests.
var protonClient = &http.Client{
	Timeout: requestTimeout,
}

// EndpointType defines the available API endpoint types used by the application.
type EndpointType string

const (
	// EndpointReportsPC retrieves ProtonDB PC reports.
	EndpointReportsPC EndpointType = "reports_pc"

	// EndpointSummary retrieves the ProtonDB report summary.
	EndpointSummary EndpointType = "summary"

	// EndpointCounts retrieves global ProtonDB report counters.
	EndpointCounts EndpointType = "counts"

	// EndpointSearch retrieves Steam application IDs and titles matching a search query.
	EndpointSearch EndpointType = "search"
)

// buildURL creates an API URL based on the endpoint type and provided value.
func buildURL(endpoint EndpointType, value string) (string, error) {
	switch endpoint {
	case EndpointReportsPC:
		return fmt.Sprintf("%s/data/reports/pc/app/%s.json", baseURL, value), nil

	case EndpointSummary:
		return fmt.Sprintf("%s/api/v1/reports/summaries/%s.json", baseURL, value), nil

	case EndpointCounts:
		return fmt.Sprintf("%s/data/counts.json", baseURL), nil

	case EndpointSearch:
		return fmt.Sprintf("%s/actions/SearchApps/%s", steamURL, url.PathEscape(value)), nil

	default:
		return "", fmt.Errorf("unknown endpoint type: %s", endpoint)
	}
}

// fetch performs an HTTP GET request and returns the response body as bytes.
func fetch(endpointURL string) ([]byte, error) {
	resp, err := protonClient.Get(endpointURL)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("bad status: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read failed: %w", err)
	}

	return body, nil
}

// decode unmarshals JSON data into the provided target.
// The target must be a pointer to the destination value.
func decode(body []byte, target any) error {
	err := json.Unmarshal(body, target)
	if err != nil {
		return fmt.Errorf("unmarshal failed: %w", err)
	}

	return nil
}

// FetchAPIData fetches and decodes data from a configured API endpoint.
//
// The endpoint parameter specifies which API endpoint to query.
// The value parameter contains the data required by the endpoint,
// such as a Steam AppID, report ID, or search query.
// The target parameter must be a pointer to the destination value.
func FetchAPIData(endpoint EndpointType, value string, target any) error {
	endpointURL, err := buildURL(endpoint, value)
	if err != nil {
		return err
	}

	body, err := fetch(endpointURL)
	if err != nil {
		return err
	}

	return decode(body, target)
}

// GetProtonDBURL creates the ProtonDB game page URL for a Steam AppID.
func GetProtonDBURL(appID string) string {
	return baseURL + "/app/" + appID
}
