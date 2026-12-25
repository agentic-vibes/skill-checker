package main

import (
	"os"

	"github.com/agentic-vibes/skill-checker/internal/cli"
)

func main() { os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr)) }
