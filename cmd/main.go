package main

import (
	"os"

	"github.com/unsubz/unsubz/src/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		os.Exit(1)
	}
}
