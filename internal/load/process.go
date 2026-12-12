package load

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"syscall"
	"time"

	"github.com/RevoTale/cms-go/internal/telemetry"
)

const (
	startupTimeout      = 5 * time.Second
	shutdownTimeout     = 5 * time.Second
	startupPollInterval = 10 * time.Millisecond
)

type ownedAPI struct {
	command *exec.Cmd
	address string
	events  processEvents
}

func startAPI(ctx context.Context, databaseURL string) (*ownedAPI, error) {
	return startAPIWithOrigin(ctx, databaseURL, "http://127.0.0.1:1", "")
}

func startAPIWithOrigin(ctx context.Context, databaseURL, origin, adminExportPath string) (*ownedAPI, error) {
	var listen net.ListenConfig

	reservation, err := listen.Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("reserve probe address: %w", err)
	}

	address := reservation.Addr().String()

	err = reservation.Close()
	if err != nil {
		return nil, fmt.Errorf("release probe address: %w", err)
	}

	command := exec.CommandContext(ctx, "bin/cms-api")
	command.Env = probeEnvironmentWithOrigin(os.Environ(), databaseURL, address, origin)

	if adminExportPath != "" {
		command.Env = append(command.Env, "CMS_ADMIN_EXPORT_PATH="+adminExportPath)
	}

	output, err := command.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("open API observations: %w", err)
	}

	command.Stderr = command.Stdout

	err = command.Start()
	if err != nil {
		closeErr := output.Close()

		return nil, fmt.Errorf("start owned API: %w", errors.Join(err, closeErr))
	}

	events := processEvents{memory: make(chan telemetry.Memory, 1), finished: make(chan struct{})}

	go readEvents(output, events)

	return &ownedAPI{command: command, address: "http://" + address, events: events}, nil
}

func (api *ownedAPI) ready(parent context.Context, client *http.Client) error {
	ctx, cancel := context.WithTimeout(parent, startupTimeout)
	defer cancel()

	for {
		err := performProbe(ctx, client, api.address, ProbeRequest(1))
		if err == nil {
			return nil
		}

		select {
		case <-api.events.finished:
			return errObservation
		case <-ctx.Done():
			return fmt.Errorf("wait for API readiness: %w", ctx.Err())
		case <-time.After(startupPollInterval):
		}
	}
}

func (api *ownedAPI) stop() error {
	err := api.command.Process.Signal(syscall.SIGTERM)
	if err != nil && !errors.Is(err, os.ErrProcessDone) {
		return fmt.Errorf("stop owned API: %w", errors.Join(err, api.kill()))
	}

	timer := time.NewTimer(shutdownTimeout)
	defer timer.Stop()

	select {
	case <-api.events.finished:
		waitErr := api.command.Wait()
		if waitErr != nil {
			return fmt.Errorf("wait for owned API: %w", waitErr)
		}

		return nil
	case <-timer.C:
		return fmt.Errorf("API shutdown deadline: %w", errors.Join(context.DeadlineExceeded, api.kill()))
	}
}

func (api *ownedAPI) kill() error {
	err := api.command.Process.Kill()
	if errors.Is(err, os.ErrProcessDone) {
		err = nil
	}

	waitErr := api.command.Wait()

	return errors.Join(err, waitErr)
}
