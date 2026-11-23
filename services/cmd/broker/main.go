// Command broker is the broker: gateway, pairing, registry, event log, approvals, placement and scheduler.
// Scaffold only: it prints its version and exits.
package main

import (
	"fmt"

	"example.com/app/services/internal/common"
)

func main() {
	fmt.Println("broker", common.Version)
}
