// Package load provides response and resource checks for owned API load experiments.
package load

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

const bytesPerKiB = 1024

var errProcessMemory = errors.New("missing, duplicate or invalid process memory counter")

// ProcessMemory contains Linux resident memory counters in bytes.
type ProcessMemory struct {
	PeakBytes uint64 `json:"peakBytes"`
	RSSBytes  uint64 `json:"rssBytes"`
}

type memoryParser struct {
	result   ProcessMemory
	peakSeen bool
	rssSeen  bool
}

// ParseProcessMemory rejects absent, duplicate, malformed or inconsistent counters.
func ParseProcessMemory(reader io.Reader) (ProcessMemory, error) {
	var parser memoryParser

	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		err := parser.line(scanner.Text())
		if err != nil {
			return ProcessMemory{}, err
		}
	}

	err := scanner.Err()
	if err != nil {
		return ProcessMemory{}, fmt.Errorf("read process status: %w", err)
	}

	if !parser.peakSeen || !parser.rssSeen || parser.result.PeakBytes < parser.result.RSSBytes {
		return ProcessMemory{}, errProcessMemory
	}

	return parser.result, nil
}

func (parser *memoryParser) line(line string) error {
	fields := strings.Fields(line)
	if len(fields) == 0 || (fields[0] != "VmHWM:" && fields[0] != "VmRSS:") {
		return nil
	}

	value, err := memoryCounter(fields)
	if err != nil {
		return err
	}

	if fields[0] == "VmHWM:" {
		if parser.peakSeen {
			return errProcessMemory
		}

		parser.peakSeen, parser.result.PeakBytes = true, value
	} else {
		if parser.rssSeen {
			return errProcessMemory
		}

		parser.rssSeen, parser.result.RSSBytes = true, value
	}

	return nil
}

func memoryCounter(fields []string) (uint64, error) {
	if len(fields) != 3 || fields[2] != "kB" {
		return 0, errProcessMemory
	}

	value, err := strconv.ParseUint(fields[1], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse process memory: %w", err)
	}

	if value == 0 || value > math.MaxUint64/bytesPerKiB {
		return 0, errProcessMemory
	}

	return value * bytesPerKiB, nil
}

// ValidateAPIPeak enforces the accepted kernel peak ceiling, including exact-boundary semantics.
func ValidateAPIPeak(observations ...ProcessMemory) error {
	if len(observations) == 0 {
		return errProcessMemory
	}

	for _, memory := range observations {
		if memory.PeakBytes == 0 || memory.RSSBytes == 0 || memory.PeakBytes < memory.RSSBytes {
			return errProcessMemory
		}

		if memory.PeakBytes > apiPeakLimit {
			return errPeak
		}
	}

	return nil
}
