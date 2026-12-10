// Command automation schedules agent prompts from a TOML registry.
package main

import (
	"os"

	"github.com/joyearnaud/automations/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
