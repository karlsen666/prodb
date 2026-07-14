package display

import (
	"fmt"

	"github.com/karlsen666/prodb/internal/models"
)

func Counts(apiResponse models.ProtonDBCounts) {
	fmt.Println("Counts fetched successfully")
	fmt.Println("Total Reports:", apiResponse.TotalReports)
	fmt.Println("Timestamp:", apiResponse.Timestamp)
}
