package cli

import (
	"fmt"
	"os"
)

const (
	ExitOK       = 0
	ExitBusiness = 1
	ExitUsage    = 2
)

func PrintErrWithHint(err error, hint string) {
	if hint == "" {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}
	fmt.Fprintf(os.Stderr, "Error: %v\nHint: %s\n", err, hint)
}
