package main

import (
	"os"

	"curlmgr/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
