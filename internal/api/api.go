package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	baseURL        = "https://www.protondb.com"
	requestTimeout = 10 * time.Second
)

// protonClient is the HTTP client used for ProtonDB requests.
var protonClient = &http.Client{
	Timeout: requestTimeout,
}

// EndpointType defines the available ProtonDB API endpoint types.
type EndpointType string

const (
	// EndpointSteamDetails retrieves Steam store information through the ProtonDB proxy endpoint.
	EndpointSteamDetails EndpointType = "steam_details"

	// EndpointReportsPC retrieves ProtonDB PC reports.
	EndpointReportsPC EndpointType = "reports_pc"

	// EndpointSummary retrieves the ProtonDB report summary.
	EndpointSummary EndpointType = "summary"

	// EndpointCounts retrieves global ProtonDB report counters.
	EndpointCounts EndpointType = "counts"
)

// buildURL creates a ProtonDB API URL based on the provided endpoint type and application ID.
func buildURL(endpoint EndpointType, appID string) (string, error) {
	switch endpoint {
	case EndpointSteamDetails:
		return fmt.Sprintf("%s/proxy/steam/api/appdetails?appids=%s", baseURL, appID), nil

	case EndpointReportsPC:
		return fmt.Sprintf("%s/data/reports/pc/app/%s.json", baseURL, appID), nil

	case EndpointSummary:
		return fmt.Sprintf("%s/api/v1/reports/summaries/%s.json", baseURL, appID), nil

	case EndpointCounts:
		return fmt.Sprintf("%s/data/counts.json", baseURL), nil

	default:
		return "", fmt.Errorf("unknown endpoint type: %s", endpoint)
	}
}

// fetch performs an HTTP GET request and returns the response body as bytes.
func fetch(url string) ([]byte, error) {
	resp, err := protonClient.Get(url)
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

// FetchProtonData fetches and decodes data from ProtonDB.
//
// The endpoint parameter specifies which ProtonDB API endpoint to query.
// The appID parameter is the Steam application ID when required by the endpoint.
// The target parameter must be a pointer to the destination value.
func FetchProtonData(endpoint EndpointType, appID string, target any) error {
	url, err := buildURL(endpoint, appID)
	if err != nil {
		return err
	}

	body, err := fetch(url)
	if err != nil {
		return err
	}

	return decode(body, target)
}
