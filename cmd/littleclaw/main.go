package main

import (
	"fmt"
	"os"

	"littleclaw/internal/app"
)

func main() {
	if err := app.Run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "littleclaw: %v\n", err)
		os.Exit(1)
	}
}
