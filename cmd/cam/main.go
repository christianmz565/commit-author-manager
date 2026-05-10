package main

import (
	"github.com/christianmz565/commit-author-manager/internal/cmd"
	"os"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
