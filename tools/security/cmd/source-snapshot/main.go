// Command source-snapshot prepares an owned candidate-source export for a local secret scan.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/RevoTale/cms-go/tools/security/sourcesnapshot"
)

func main() { os.Exit(exitCode()) }

func exitCode() int {
	repository := flag.String("repository", ".", "CMS-Go repository")
	destination := flag.String("destination", "", "fresh owned snapshot directory")

	flag.Parse()

	ctx, stop := context.WithTimeout(context.Background(), time.Minute)
	defer stop()

	count, err := sourcesnapshot.Create(ctx, *repository, *destination)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}

	_, writeErr := fmt.Fprintf(os.Stdout, "exported %d candidate source files\n", count)
	if writeErr != nil {
		return 1
	}

	return 0
}
