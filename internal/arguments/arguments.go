package arguments

import (
	"fmt"
	"strconv"
)

// Action represents the operation requested by the user.
type Action int

const (
	ActionFind Action = iota
	ActionSearch
	ActionURL
	ActionHelp
	ActionVersion
)

// ParseArgs parses command-line arguments and returns the requested action and value.
func ParseArgs(args []string) (Action, string, error) {
	if len(args) < 2 {
		return ActionHelp, "", nil
	}

	switch args[1] {

	case "-h", "--help":
		return ActionHelp, "", nil

	case "-v", "--version":
		return ActionVersion, "", nil

	case "-s", "--search":
		if len(args) < 3 {
			return ActionSearch, "", fmt.Errorf("missing search query")
		}
		return ActionSearch, args[2], nil

	case "-u", "--url":
		if len(args) < 3 {
			return ActionURL, "", fmt.Errorf("missing Steam AppID")
		}
		return ActionURL, args[2], nil

	case "-f", "--find":
		if len(args) < 3 {
			return ActionFind, "", fmt.Errorf("missing Steam AppID")
		}
		return ActionFind, args[2], nil
	}

	// no flag? Assume AppID
	_, err := strconv.ParseInt(args[1], 10, 64)
	isNumeric := err == nil

	if isNumeric {
		return ActionFind, args[1], nil
	}

	return ActionHelp, "", fmt.Errorf("unknown argument %s", args[1])
}
