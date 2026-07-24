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
	"strings"
)

// VersionStr contains the application version.
// It is overwritten at build time using linker flags (-ldflags).
var VersionStr = "dev"

// Help displays the command-line usage, available options, and examples.
func Help() {
	fmt.Println("Usage:")
	fmt.Println("      prodb <Steam AppID>")
	fmt.Println("      prodb [options] <Steam AppID>")
	fmt.Println("      prodb --search <game title>")
	fmt.Println("      prodb -u <Steam AppID>")
	fmt.Println("")
	fmt.Println("Examples:")
	fmt.Println("      prodb 3159330")
	fmt.Println("      prodb -s Assassins Creed")
	fmt.Println("      prodb -u 3159330")
	fmt.Println("      prodb -f 3159330")
	fmt.Println("")
	fmt.Println("Options:")
	fmt.Println("     -s, --search   Search Steam for a game title and list their AppIDs.")
	fmt.Println("     -u, --url      Display URL to ProtonDB reports website for a given Steam AppID.")
	fmt.Println("     -f, --find     Display ProtonDB information for a Steam AppID (default)")
	fmt.Println("")
	fmt.Println("     -h, --help     Display this help and exit")
	fmt.Println("     -v, --version  Display version information and exit")
}

// Version displays the current application version.
func Version() {
	fmt.Printf("prodb version: %s\n", VersionStr)
}

// URL displays the ProtonDB URL for a game.
func URL(protonDBUrl string) {
	const width = 52

	border := "+" + strings.Repeat("-", width+2) + "+"

	fmt.Println(border)
	fmt.Printf("| %-*s |\n", width, "URL:")
	fmt.Printf("|     %-*s |\n", width-4, protonDBUrl)
	fmt.Println(border)
}
