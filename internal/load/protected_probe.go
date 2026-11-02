package load

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"time"
)

const protectedProbeTimeout = 90 * time.Second

var errProtectedProbe = errors.New("protected probe requires a local provider, mapped principal and HTTP client")

// ProtectedProbe selects native local identity verification without storing credentials in reports.
type ProtectedProbe struct {
	OryPublicOrigin string
	Expected        ExpectedViewer
}

// Validate rejects external or noncanonical provider destinations before launching any process.
func (probe ProtectedProbe) Validate() error {
	if !probe.Expected.valid() || !validProbeOrigin(probe.OryPublicOrigin) {
		return errProtectedProbe
	}

	return nil
}

func validProbeOrigin(origin string) bool {
	parsed, err := url.Parse(origin)
	if err != nil {
		return false
	}

	host, port, err := net.SplitHostPort(parsed.Host)
	if err != nil {
		return false
	}

	address, err := netip.ParseAddr(host)
	if err != nil || !address.IsLoopback() || address.Is4In6() {
		return false
	}

	number, err := strconv.Atoi(port)
	if err != nil || number < 1 || number > 65535 || number == 80 {
		return false
	}

	return origin == "http://"+net.JoinHostPort(address.String(), strconv.Itoa(number))
}

// RunProtectedProbe measures an owned API child; caller-provided credentials remain outside that process report.
func RunProtectedProbe(
	parent context.Context, databaseURL string, probe ProtectedProbe, client *http.Client,
) (Report, error) {
	var report Report

	err := probe.Validate()
	if err != nil || client == nil {
		return report, errProtectedProbe
	}

	err = ValidateLocalDatabase(databaseURL)
	if err != nil {
		return report, err
	}

	ctx, cancel := context.WithTimeout(parent, protectedProbeTimeout)
	defer cancel()

	api, err := startAPIWithOrigin(ctx, databaseURL, probe.OryPublicOrigin)
	if err != nil {
		return report, err
	}

	bounded := *client
	bounded.CheckRedirect = func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }

	if bounded.Timeout <= 0 || bounded.Timeout > requestTimeout {
		bounded.Timeout = requestTimeout
	}

	report, runErr := api.measureWith(ctx, measurementPlan{
		scope:  "P03 protected feasibility: equal live/ready/publicLocales/viewer; full CMS mix pending",
		client: &bounded,
		workload: func(ctx context.Context, client *http.Client, address string, seconds int) (Workload, error) {
			return RunProtectedWorkload(ctx, client, address, seconds, probe.Expected)
		},
	})
	stopErr := api.stop()

	if runErr != nil || stopErr != nil {
		report.Passed = false
	}

	return report, errors.Join(runErr, stopErr)
}
