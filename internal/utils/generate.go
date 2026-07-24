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
	"math"
	"strconv"

	"github.com/karlsen666/prodb/internal/models"
)

// protonDBHash31 generates the hash used by ProtonDB when creating report IDs.
//
// ProtonDB does not expose report JSON files using Steam AppIDs directly.
// Instead, the frontend generates numeric filenames using a hash algorithm.
// This function reproduces the JavaScript implementation used by ProtonDB.
func protonDBHash31(s string) uint32 {
	s = s + "m"
	var acc int32

	for _, char := range s {
		acc = (acc << 5) - acc + int32(char)
	}

	if acc < 0 {
		// #nosec G115 -- conversion is safe because acc is int32 and handled above.
		return uint32(-int64(acc))
	}
	return uint32(acc)
}

// generateReportPart creates an intermediate value used during ProtonDB report ID generation.
//
// The ProtonDB frontend combines multiple values including the Steam AppID,
// report count, timestamp, and page number before hashing them.
// This function reproduces the internal calculation used by the frontend.
func generateReportPart(multiplier int64, prefix string, timestamp string) string {
	prefixNum, _ := strconv.ParseFloat(prefix, 64)
	timestampNum, _ := strconv.ParseFloat(timestamp, 64)

	product := float64(multiplier) * math.Mod(prefixNum, timestampNum)

	var productStr string
	if product == math.Trunc(product) {
		productStr = strconv.FormatInt(int64(product), 10)
	} else {
		productStr = strconv.FormatFloat(product, 'g', -1, 64)
	}
	return fmt.Sprintf("%sp%s", prefix, productStr)
}

// GenerateReportFileID generates the filename identifier used by ProtonDB report endpoints.
//
// ProtonDB report files are stored using generated numeric identifiers rather
// than Steam AppIDs. The identifier is calculated from:
//
//   - the Steam AppID
//   - ProtonDB's global report count
//   - ProtonDB's global timestamp
//   - the requested report page
//
// The generated ID can be used to retrieve report JSON data from ProtonDB.
//
// The returned identifier is used as the filename component in ProtonDB's
// report data endpoints.
//
// ProtonDB counters change over time. ProtonDBCounts should be fetched
// immediately before calling this function to ensure the generated identifier
// matches the current report data.
func GenerateReportFileID(appID int64, counts models.ProtonDBCounts, page int64) string {
	reportCount := strconv.FormatInt(counts.TotalReports, 10)
	timestamp := strconv.FormatInt(counts.Timestamp, 10)

	// generateReportPart expects the second argument as the original string value,
	// matching protonDB's JavaScript implementation.
	appIDStr := strconv.FormatInt(appID, 10)

	reportPart := generateReportPart(appID, reportCount, timestamp)
	pagePart := generateReportPart(page, appIDStr, timestamp)

	// Build the same string ProtonDB hashes in their frontend
	valueToHash := "p" + reportPart + "*vRT" + pagePart + "undefined"

	return strconv.FormatUint(uint64(protonDBHash31(valueToHash)), 10)
}
