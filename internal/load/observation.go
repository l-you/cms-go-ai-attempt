package load

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"syscall"
	"time"

	"github.com/RevoTale/cms-go/internal/telemetry"
)

const observationTimeout = 5 * time.Second

var errObservation = errors.New("owned API memory observation unavailable")

// Observation combines actual kernel and runtime counters without forcing collection.
type Observation struct {
	Kernel  ProcessMemory    `json:"kernel"`
	Runtime telemetry.Memory `json:"runtime"`
}

type processEvents struct {
	memory   chan telemetry.Memory
	finished chan struct{}
}

func readEvents(reader io.ReadCloser, events processEvents) {
	defer close(events.finished)

	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		var event struct {
			Message  string           `json:"msg"`
			Snapshot telemetry.Memory `json:"snapshot"`
		}

		err := json.Unmarshal(scanner.Bytes(), &event)
		if err == nil && event.Message == "api.memory" {
			select {
			case events.memory <- event.Snapshot:
			default:
			}
		}
	}
}

func observeProcess(parent context.Context, process *os.Process, events processEvents) (Observation, error) {
	ctx, cancel := context.WithTimeout(parent, observationTimeout)
	defer cancel()

	err := process.Signal(syscall.SIGUSR1)
	if err != nil {
		return Observation{}, fmt.Errorf("signal owned API: %w", err)
	}

	select {
	case snapshot := <-events.memory:
		kernel, readErr := readProcessMemory(process.Pid)
		if readErr != nil {
			return Observation{}, readErr
		}

		return Observation{Kernel: kernel, Runtime: snapshot}, nil
	case <-ctx.Done():
		return Observation{}, errObservation
	case <-events.finished:
		return Observation{}, errObservation
	}
}

func readProcessMemory(processID int) (ProcessMemory, error) {
	file, err := os.OpenInRoot("/proc", strconv.Itoa(processID)+"/status")
	if err != nil {
		return ProcessMemory{}, fmt.Errorf("open owned API status: %w", err)
	}

	result, readErr := ParseProcessMemory(file)

	closeErr := file.Close()
	if readErr != nil || closeErr != nil {
		return ProcessMemory{}, fmt.Errorf("read owned API status: %w", errors.Join(readErr, closeErr))
	}

	return result, nil
}
