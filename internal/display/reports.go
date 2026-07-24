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
	"github.com/karlsen666/prodb/internal/utils"
)

// GameReports displays ProtonDB reports for a game.
// The limit parameter controls the maximum number of reports displayed.
func GameReports(url string, reportResponse models.GameAPIResponse, limit int) {
	fmt.Println("")
	URL(url)
	fmt.Println("")
	fmt.Println("Game Reports...")

	for _, report := range reportResponse.Reports[:limit] {
		fmt.Printf("\n----------------------------------------------------------\n")
		utils.PrintIfSet("Nickname", report.Contributor.Steam.Nickname)
		fmt.Println("----------------------------")
		utils.PrintIfSet("Launcher", report.Responses.Launcher)
		fmt.Println("")
		utils.PrintIfSet("Launch Options", report.Responses.LaunchOptions)

		// Safe Check for FollowUp
		fmt.Println("")
		fmt.Println("Follow Up:")
		if report.Responses.FollowUp != nil {
			utils.PrintIfSet("    Stability", report.Responses.FollowUp.StabilityFaults)
			utils.PrintIfSet("    Performance", report.Responses.FollowUp.PerformanceFaults)
		}

		// Safe Check for Notes
		fmt.Println("Notes:")
		if report.Responses.Notes != nil {
			utils.PrintIfSet("    Launcher", report.Responses.Notes.Launcher)
			utils.PrintIfSet("    Customizations", report.Responses.Notes.CustomizationsUsed)
			utils.PrintIfSet("    Stability Faults", report.Responses.Notes.StabilityFaults)
			utils.PrintIfSet("    Performance Faults", report.Responses.Notes.PerformanceFaults)
			utils.PrintIfSet("    Windowing Faults", report.Responses.Notes.WindowingFaults)
			utils.PrintIfSet("    Verdict", report.Responses.Notes.Verdict)
			utils.PrintIfSet("    Significant Bugs", report.Responses.Notes.SignificantBugs)
		}

		fmt.Println("")
		utils.PrintIfSet("Proton Version", report.Responses.ProtonVersion)
		utils.PrintIfSet("Custom Proton Version", report.Responses.CustomProtonVersion)

		fmt.Println("")
		utils.PrintIfSet("Stability Faults", report.Responses.StabilityFaults)
		utils.PrintIfSet("Verdict", report.Responses.StabilityFaults)

		fmt.Println("")
		utils.PrintIfSet("Concluding Notes", report.Responses.ConcludingNotes)
		fmt.Println("")
		fmt.Println("Hardware:")
		fmt.Println("    CPU:", report.Device.Inferred.Steam.CPU)
		fmt.Println("    GPU:", report.Device.Inferred.Steam.GPU)
		fmt.Println("    GPU Driver:", report.Device.Inferred.Steam.GPUDriver)
		fmt.Println("    Kernel:", report.Device.Inferred.Steam.Kernel)
		fmt.Println("    OS:", report.Device.Inferred.Steam.OS)
		fmt.Println("    xWindowManager:", report.Device.Inferred.Steam.XWindowManager)
		fmt.Println("")
	}

}
