# prodb

A terminal client for searching Steam games and viewing ProtonDB compatibility reports.

## Description

prodb is a terminal-based client for retrieving ProtonDB information about Steam games.

It allows users to:
- Search Steam community for games and find their AppID.
- Retrieve ProtonDB summaries.
- Retrieve ProtonDB user reports.
- Display ProtonDB report information directly in the terminal.

The application uses Steam's search endpoint to locate games and ProtonDB's data endpoints to retrieve compatibility reports.

## Motivation

ProtonDB is a valuable resource for Linux gamers using Steam and Proton, but checking game compatibility usually requires opening a browser and navigating through multiple pages.
As an avid Linux user, I usually live in the terminal unless I am gaming.

The goal of prodb is to provide me with a fast terminal-based way to:
- Quickly check whether a game works with Proton.
- View a few of the compatibility reports without leaving the terminal.
- Integrate ProtonDB information into a Linux-focused workflow.
- Get the direct URL for a given game to open directly in a browser from the terminal.

I decided to create this project in Go to increase my familiarity with the language.

## Visuals

### Game Search

![Search example](images/search.png)

### ProtonDB Report Display

![Report example](images/report.png)


## Installation

### Requirements

- Go 1.26 or newer

### Build from source

Clone the repository:

```bash
git clone https://github.com/karlsen666/prodb.git
cd prodb
```

The additional `-ldflags` argument replaces `VersionStr` at build time with the current Git tag. This allows `prodb -v` to display the correct application version.

```bash
go build -ldflags "-X github.com/karlsen666/prodb/internal/display.VersionStr=$(git describe --tags --abbrev=0)" -o prodb main.go
```

```bash
./prodb --version
```

## Quick Start

Search for a game:

```bash
prodb --search "Assassin's Creed"
```

Example output:

```
Search for Games AppID...
Assassin's Creed Black Flag Resynced (AppID) = 3751950
Assassin's Creed Odyssey (AppID) = 812140
Assassin's Creed Shadows (AppID) = 3159330
```

Check a game:

```bash
prodb 3751950

#or
prodb --find 3751950
```

Example output:

```
./prodb 3751950
Game Summary...
Score: 0.76
Tier: gold
Trending Tier: gold
Total Reports: 87

Found 40 PC reports
Page: 1
....
```

Display only the ProtonDB URL:
```bash
prodb --url 3751950
```

Example output:

```
+------------------------------------------------------+
| URL:                                                 |
|     https://www.protondb.com/app/3751950             |
+------------------------------------------------------+
```

## Usage
```text
prodb <Steam AppID>

prodb [options] <Steam AppID>

prodb --search <game title>
```

Options:
| **Option** | **Description** |
|------------|----------------|
| `-s, --search` | Search Steam for appID using a game title |
| `-f, --find` | Display ProtonDB information/report for a Steam AppID |
| `-u, --url` | Display the ProtonDB URL for a Steam AppID |
| `-h, --help` | Display help information |
| `-v, --version` | Display version information |

---

## Roadmap

Completed:

 - [x] ProtonDB API integration
 - [x] Steam game search
 - [x] CLI argument parsing
 - [x] Display ProtonDB summaries
 - [x] Display ProtonDB reports

Planned
 - [ ] Improve terminal UI
 - [ ] Improve report filtering/display
 - [ ] Add more user customization options

## Authors and acknowledgment

Author: R. Karlsen

A huge thanks to all the wonderful people who work on the ProtonDB project.


## Project status

Current status: Pre-release / Active development

## Contributing

At the moment, I am not actively looking for contributors.

If you find a bug or have suggestions, feel free to open an issue.


## License

prodb is licensed under the GNU General Public License version 2.0 only.

See the [LICENSE](LICENSE) file for details.
