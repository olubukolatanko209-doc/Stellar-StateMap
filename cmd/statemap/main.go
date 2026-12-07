// Command statemap is the StateMap CLI. It provides commands to inventory
// contracts, inspect expiring entries, export key files for TTL tools, and
// verify StateMap's records against the live network.
package main

import (
	"fmt"
	"os"
)

// version is set at build time via -ldflags.
var version = "dev"

func main() {
	if err := rootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
