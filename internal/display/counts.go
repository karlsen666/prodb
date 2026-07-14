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
