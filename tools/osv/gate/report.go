// Package gate evaluates the pinned OSV scanner's complete lockfile report.
package gate

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"path/filepath"
	"strconv"
)

const highRiskScore = 7

var (
	// ErrScanner identifies execution, network and empty-scan failures.
	ErrScanner = errors.New("OSV scanner did not complete")
	// ErrReport identifies incomplete or contradictory structured output.
	ErrReport = errors.New("invalid or incomplete OSV report")
	// ErrHighRisk identifies a CVSS score at or above the accepted high threshold.
	ErrHighRisk = errors.New("high or critical dependency vulnerability")
	// ErrUnresolved identifies missing or invalid upstream severity.
	ErrUnresolved = errors.New("unresolved vulnerability severity")
)

// Summary counts package-source occurrences and alias-deduplicated finding groups.
type Summary struct {
	Sources    int `json:"sources"`
	Packages   int `json:"packages"`
	Groups     int `json:"groups"`
	HighRisk   int `json:"highRisk"`
	Unresolved int `json:"unresolved"`
}

type report struct {
	Results []source `json:"results"`
}

type source struct {
	Source struct {
		Path string `json:"path"`
		Type string `json:"type"`
	} `json:"source"`
	Packages []dependency `json:"packages"`
}

type dependency struct {
	Package struct {
		Name      string `json:"name"`
		Version   string `json:"version"`
		Ecosystem string `json:"ecosystem"`
	} `json:"package"`
	Vulnerabilities []struct {
		ID string `json:"id"`
	} `json:"vulnerabilities"`
	Groups []group `json:"groups"`
}

type group struct {
	IDs         []string `json:"ids"`
	MaxSeverity string   `json:"max_severity"`
}

// Assess accepts only completed scanner exit0/1 with every requested source present.
// It preserves lower-severity findings and refuses unknown scores instead of assuming zero.
func Assess(input io.Reader, scannerExit int, expected []string) (Summary, error) {
	if scannerExit != 0 && scannerExit != 1 {
		return Summary{}, fmt.Errorf("%w: exit%d", ErrScanner, scannerExit)
	}

	decoded, err := decode(input)
	if err != nil {
		return Summary{}, err
	}

	summary, err := inspect(decoded, expected)
	if err != nil {
		return Summary{}, err
	}

	if scannerExit == 0 && summary.Groups != 0 || scannerExit == 1 && summary.Groups == 0 {
		return Summary{}, fmt.Errorf("%w: exit disagrees with findings", ErrReport)
	}

	return summary, decision(summary)
}

func decode(input io.Reader) (report, error) {
	var decoded report

	body, err := io.ReadAll(input)
	if err != nil {
		return report{}, fmt.Errorf("%w: read: %w", ErrReport, err)
	}

	decoder := json.NewDecoder(bytes.NewReader(body))

	err = checkJSONValue(decoder)
	if err != nil {
		return report{}, fmt.Errorf("%w: decode: %w", ErrReport, err)
	}

	var trailing json.RawMessage

	err = decoder.Decode(&trailing)
	if !errors.Is(err, io.EOF) {
		return report{}, fmt.Errorf("%w: trailing data", ErrReport)
	}

	err = json.Unmarshal(body, &decoded)
	if err != nil {
		return report{}, fmt.Errorf("%w: decode: %w", ErrReport, err)
	}

	return decoded, nil
}

func inspect(decoded report, expected []string) (Summary, error) {
	remaining, err := expectedSources(expected)
	if err != nil {
		return Summary{}, err
	}

	var summary Summary

	for _, origin := range decoded.Results {
		path := filepath.Clean(origin.Source.Path)
		if !remaining[path] || origin.Source.Type != "lockfile" || len(origin.Packages) == 0 {
			return Summary{}, fmt.Errorf("%w: missing, duplicate or unexpected source", ErrReport)
		}

		delete(remaining, path)

		summary.Sources++

		for _, dependency := range origin.Packages {
			err = inspectDependency(dependency, &summary)
			if err != nil {
				return Summary{}, err
			}
		}
	}

	if len(remaining) != 0 {
		return Summary{}, fmt.Errorf("%w: requested sources absent", ErrReport)
	}

	return summary, nil
}

func expectedSources(paths []string) (map[string]bool, error) {
	if len(paths) == 0 {
		return nil, fmt.Errorf("%w: empty requested inventory", ErrReport)
	}

	result := make(map[string]bool, len(paths))

	for _, path := range paths {
		clean := filepath.Clean(path)
		if !filepath.IsAbs(clean) || result[clean] {
			return nil, fmt.Errorf("%w: invalid requested inventory", ErrReport)
		}

		result[clean] = true
	}

	return result, nil
}

func inspectDependency(dependency dependency, summary *Summary) error {
	if dependency.Package.Name == "" || dependency.Package.Version == "" || dependency.Package.Ecosystem == "" {
		return fmt.Errorf("%w: empty package identity", ErrReport)
	}

	remaining := make(map[string]bool, len(dependency.Vulnerabilities))
	for _, vulnerability := range dependency.Vulnerabilities {
		if vulnerability.ID == "" || remaining[vulnerability.ID] {
			return fmt.Errorf("%w: empty or duplicate advisory", ErrReport)
		}

		remaining[vulnerability.ID] = true
	}

	for _, finding := range dependency.Groups {
		err := inspectGroup(finding, remaining, summary)
		if err != nil {
			return err
		}
	}

	if len(remaining) != 0 {
		return fmt.Errorf("%w: advisories lack finding groups", ErrReport)
	}

	summary.Packages++

	return nil
}

func inspectGroup(finding group, remaining map[string]bool, summary *Summary) error {
	if len(finding.IDs) == 0 {
		return fmt.Errorf("%w: empty finding group", ErrReport)
	}

	for _, id := range finding.IDs {
		if !remaining[id] {
			return fmt.Errorf("%w: finding group does not match advisories", ErrReport)
		}

		delete(remaining, id)
	}

	summary.Groups++

	score, err := strconv.ParseFloat(finding.MaxSeverity, 64)
	if err != nil || math.IsNaN(score) || math.IsInf(score, 0) || score < 0 || score > 10 {
		summary.Unresolved++
	} else if score >= highRiskScore {
		summary.HighRisk++
	}

	return nil
}

func decision(summary Summary) error {
	var high, unresolved error

	if summary.HighRisk > 0 {
		high = ErrHighRisk
	}

	if summary.Unresolved > 0 {
		unresolved = ErrUnresolved
	}

	return errors.Join(high, unresolved)
}
