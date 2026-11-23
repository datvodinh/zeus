// Command daemon is the daemon on every machine: run, pair, mcp, hook, credhelper and egress subcommands.
// Scaffold only: it prints its version and exits.
package main

import (
	"fmt"

	"example.com/app/services/internal/common"
)

func main() {
	fmt.Println("daemon", common.Version)
}
