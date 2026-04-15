package main

import (
	"os"

	"github.com/tianchangNorth/curlmgr/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
