package display

import (
	"fmt"

	"github.com/karlsen666/prodb/internal/models"
	"github.com/karlsen666/prodb/internal/utils"
)

// GameReports displays ProtonDB reports for a game.
// The limit parameter controls the maximum number of reports displayed.
func GameReports(apiReports models.GameAPIResponse, limit int) {

	for _, apiReports := range apiReports.Reports[:limit] {
		fmt.Printf("\n----------------------------------------------------------\n")
		utils.PrintIfSet("Nickname", apiReports.Contributor.Steam.Nickname)
		fmt.Println("----------------------------")
		utils.PrintIfSet("Launcher", apiReports.Responses.Launcher)
		fmt.Println("")
		utils.PrintIfSet("Launch Options", apiReports.Responses.LaunchOptions)

		// Safe Check for FollowUp
		fmt.Println("")
		fmt.Println("Follow Up:")
		if apiReports.Responses.FollowUp != nil {
			utils.PrintIfSet("    Stability", apiReports.Responses.FollowUp.StabilityFaults)
			utils.PrintIfSet("    Performance", apiReports.Responses.FollowUp.PerformanceFaults)
		}

		// Safe Check for Notes
		fmt.Println("Notes:")
		if apiReports.Responses.Notes != nil {
			utils.PrintIfSet("    Launcher", apiReports.Responses.Notes.Launcher)
			utils.PrintIfSet("    Customizations", apiReports.Responses.Notes.CustomizationsUsed)
			utils.PrintIfSet("    Stability Faults", apiReports.Responses.Notes.StabilityFaults)
			utils.PrintIfSet("    Performance Faults", apiReports.Responses.Notes.PerformanceFaults)
			utils.PrintIfSet("    Windowing Faults", apiReports.Responses.Notes.WindowingFaults)
			utils.PrintIfSet("    Verdict", apiReports.Responses.Notes.Verdict)
			utils.PrintIfSet("    Significant Bugs", apiReports.Responses.Notes.SignificantBugs)
		}

		fmt.Println("")
		utils.PrintIfSet("Proton Version", apiReports.Responses.ProtonVersion)
		utils.PrintIfSet("Custom Proton Version", apiReports.Responses.CustomProtonVersion)

		fmt.Println("")
		utils.PrintIfSet("Stability Faults", apiReports.Responses.StabilityFaults)
		utils.PrintIfSet("Verdict", apiReports.Responses.StabilityFaults)

		fmt.Println("")
		utils.PrintIfSet("Concluding Notes", apiReports.Responses.ConcludingNotes)
		fmt.Println("")
		fmt.Println("Hardware:")
		fmt.Println("    CPU:", apiReports.Device.Inferred.Steam.CPU)
		fmt.Println("    GPU:", apiReports.Device.Inferred.Steam.GPU)
		fmt.Println("    GPU Driver:", apiReports.Device.Inferred.Steam.GPUDriver)
		fmt.Println("    Kernel:", apiReports.Device.Inferred.Steam.Kernel)
		fmt.Println("    OS:", apiReports.Device.Inferred.Steam.OS)
		fmt.Println("    xWindowManager:", apiReports.Device.Inferred.Steam.XWindowManager)
		fmt.Println("")
	}

}
