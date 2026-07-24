# prodb

A cli/terminal program to check a game up against protondb.com

## Description


## Visuals


## Installation


## Usage

## Build

the additional argument below is to make replace the VersionStr in the code with the current version tag, this way when running `prodb -v` it will show the correct version

```bash
go build -ldflags "-X 'github.com/karlsen666/prodb/display.VersionStr=$(git describe --tags --always --dirty)'" -o prodb main.go
```


## Roadmap


## Authors and acknowledgment
Author: R. Karlsen

and a huge thanks to all the wonderful people who work on the protondb.com project.


## Project status
