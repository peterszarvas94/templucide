package main

import (
	"os"

	"github.com/peterszarvas94/templucide/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		os.Exit(1)
	}
}
