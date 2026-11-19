package main

import (
	"errors"
	"fmt"
	"io"
	"math/big"
	"strings"

	"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage"
	"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/coverage"
)

const percentScale = 100

var (
	errScope     = errors.New("scope must be core or go")
	errThreshold = errors.New("coverage threshold not met")
)

// meetsThreshold compares exact ratios; the reporter rounds percentages before comparison.
func meetsThreshold(covered, total, threshold int64) bool {
	if total <= 0 || covered < 0 || covered > total {
		return false
	}

	return big.NewRat(covered, total).Cmp(big.NewRat(threshold, percentScale)) >= 0
}

func checkCoverage(profile, source, scope string, output io.Writer) error {
	threshold := 80
	if scope == "core" {
		threshold = 90
	} else if scope != "go" {
		return errScope
	}

	var config testcoverage.Config

	config.Profile = profile
	config.SourceDir = source
	config.Threshold.Total = threshold
	config.Exclude.Paths = []string{
		`^internal/adapters/postgres/sqlgen/`,
		`^internal/transport/graphql/generated/`,
		`^internal/transport/graphql/model/`,
	}

	stats, err := testcoverage.GenerateCoverageStats(config)
	if err != nil {
		return fmt.Errorf("read coverage: %w", err)
	}

	if scope == "core" {
		stats = coreStats(stats)
	}

	result := testcoverage.Analyze(config, stats, nil)
	testcoverage.ReportForHuman(output, result, config)

	total := result.TotalStats
	if !meetsThreshold(total.Covered, total.Total, int64(threshold)) {
		return fmt.Errorf("%w: %s coverage requires a nonempty exact ratio >= %d%%; got %d/%d statements",
			errThreshold, scope, threshold, total.Covered, total.Total)
	}

	return nil
}

func coreStats(stats []coverage.Stats) []coverage.Stats {
	core := make([]coverage.Stats, 0, len(stats))

	for _, stat := range stats {
		if strings.HasPrefix(stat.Name, "internal/core/") {
			core = append(core, stat)
		}
	}

	return core
}
