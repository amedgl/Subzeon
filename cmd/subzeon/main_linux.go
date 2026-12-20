package main

import (
	"log/slog"
	"os"

	"github.com/amedgl/Subzeon/internal/cli"
)

func main() {
	if err := cli.Command().Execute(); err != nil {
		slog.Error("subzeon", "error", err)
		os.Exit(1)
	}
}
