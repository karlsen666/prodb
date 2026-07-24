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

package models

// GameSummary contains the aggregated ProtonDB rating information for a game.
type GameSummary struct {
	Score        float64 `json:"score"`
	Tier         string  `json:"tier"`
	TrendingTier string  `json:"trendingTier"`
	TotalReports int32   `json:"total"`
}

// GameAPIResponse represents a paginated response containing ProtonDB reports.
type GameAPIResponse struct {
	Page           int32        `json:"page"`
	ReportsPerPage int32        `json:"perPage"`
	Reports        []GameReport `json:"reports"`
}

// GameReport represents an individual ProtonDB compatibility report.
type GameReport struct {
	Contributor Contributor `json:"contributor"`
	Responses   Responses   `json:"responses"`
	Device      Device      `json:"device"`
	Timestamp   int64       `json:"timestamp"`
}

// Contributor contains information about the user who submitted a ProtonDB report.
type Contributor struct {
	ID          string          `json:"id"`
	ReportTally int             `json:"reportTally"`
	Steam       SteamContibutor `json:"steam"`
}

// SteamContributor contains Steam account information associated with a ProtonDB report.
type SteamContibutor struct {
	Owned    bool   `json:"owned"`
	Playtime int    `json:"playtime"`
	Nickname string `json:"nickname"`
}

// Responses contains the compatibility answers and notes submitted in a ProtonDB report.
type Responses struct {
	AudioFaults         string          `json:"audioFaults"`
	ConcludingNotes     string          `json:"concludingNotes"`
	CustomProtonVersion string          `json:"customProtonVersion"`
	CustomizationsUsed  *Customizations `json:"customizationsUsed"`
	FollowUp            *FollowUp       `json:"followUp"`
	LaunchOptions       string          `json:"launchOptions"`
	Launcher            string          `json:"launcher"`
	Opens               string          `json:"opens"`
	StartsPlay          string          `json:"startsPlay"`
	TriedOob            string          `json:"triedOob"`
	Notes               *Notes          `json:"notes"`
	PerformanceFaults   string          `json:"performanceFaults"`
	SaveGameFaults      string          `json:"saveGameFaults"`
	SignificantBugs     string          `json:"significantBugs"`
	StabilityFaults     string          `json:"stabilityFaults"`
	Variant             string          `json:"variant"`
	Verdict             string          `json:"verdict"`
	VerdictOOB          string          `json:"verdictOob"`
	WindowingFaults     string          `json:"windowingFaults"`
	ProtonVersion       string          `json:"protonVersion"`
}

// Customizations contains additional compatibility configuration sometimes used by a report.
type Customizations struct {
	Lutris bool `json:"lutris"`
}

// FollowUp contains additional report information submitted after the initial report.
type FollowUp struct {
	StabilityFaults   string `json:"stabilityFaults"`
	PerformanceFaults string `json:"performanceFaults"`
}

// Notes contains additional details provided by the contributor.
type Notes struct {
	Launcher           string `json:"launcher"`
	CustomizationsUsed string `json:"customizationsUsed"`
	StabilityFaults    string `json:"stabilityFaults"`
	PerformanceFaults  string `json:"performanceFaults"`
	WindowingFaults    string `json:"windowingFaults"`
	Verdict            string `json:"verdict"`
	SignificantBugs    string `json:"significantBugs"` // Based on report #3
}

// Device contains hardware and system information associated with a ProtonDB report.
type Device struct {
	HardwareType string     `json:"hardwareType"`
	Inferred     DeviceInfo `json:"inferred"`
}

// DeviceInfo contains inferred device information from the report.
type DeviceInfo struct {
	Steam SteamDevice `json:"steam"`
}

// SteamDevice contains Steam-detected hardware and system information.
type SteamDevice struct {
	CPU                 string `json:"cpu"`
	GPU                 string `json:"gpu"`
	GPUDriver           string `json:"gpuDriver"`
	Kernel              string `json:"kernel"`
	OS                  string `json:"os"`
	RAM                 string `json:"ram"`
	SteamRuntimeVersion string `json:"steamRuntimeVersion"`
	XWindowManager      string `json:"xWindowManager"`
}

// ProtonDBCounts contains the global counters used by ProtonDB when generating
// report file identifiers.
//
// ProtonDB does not expose report JSON files using the Steam AppID directly.
// Instead, the frontend generates a filename using the current global report
// count and timestamp. These values are fetched from ProtonDB's counts.json
// endpoint and must match the values used when generating the identifier.
//
// Because these values change when ProtonDB receives new reports, they should
// be fetched immediately before generating a report file ID.
type ProtonDBCounts struct {
	TotalReports int64 `json:"reports"`
	Timestamp    int64 `json:"timestamp"`
}

// SearchResult represents a Steam application returned by the Steam Community search endpoint.
type SearchResult struct {
	AppID string `json:"appid"`
	Name  string `json:"name"`
}
