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
package display

import (
	"fmt"

	"github.com/karlsen666/prodb/internal/models"
)

// Counts displays the global ProtonDB report counters used for report identification.
// These counters are required when generating ProtonDB report IDs.
func Counts(counts models.ProtonDBCounts) {
	fmt.Println("Counts fetched successfully")
	fmt.Println("Total Reports:", counts.TotalReports)
	fmt.Println("Timestamp:", counts.Timestamp)
}
