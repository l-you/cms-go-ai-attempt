// Command coverage reports pinned go-test-coverage statistics with exact aggregate gates.
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	profile := flag.String("profile", "coverage/go.out", "atomic Go coverage profile")
	source := flag.String("source", ".", "CMS module source directory")
	scope := flag.String("scope", "go", "core (90%) or go (80%)")

	flag.Parse()

	err := checkCoverage(*profile, *source, *scope, os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
