// Command coordinator is the coordinator service: one wake loop per project, hosted on a harness.
// Scaffold only: it prints its version and exits.
package main

import (
	"fmt"

	"example.com/app/services/internal/common"
)

func main() {
	fmt.Println("coordinator", common.Version)
}
