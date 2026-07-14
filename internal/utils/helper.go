package utils

import "fmt"

// PrintIfSet prints a label and value only when the value is not empty.
// Empty values are skipped.
func PrintIfSet(label, value string) {
	if value != "" {
		fmt.Printf("%s: %s\n", label, value)
	}
}
