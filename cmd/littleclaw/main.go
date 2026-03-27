package main

import (
	"fmt"
	"os"

	"littleclaw/internal/config"
	"littleclaw/internal/tui"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "load config: %v\n", err)
		os.Exit(1)
	}
	if err := tui.Run(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "littleclaw: %v\n", err)
		os.Exit(1)
	}
}
