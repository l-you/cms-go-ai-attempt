package authproxy_test

import (
	"net/netip"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/RevoTale/cms-go/internal/transport/authproxy"
)

func TestRateLimiterIndependentBucketsAndRefill(t *testing.T) {
	t.Parallel()

	limiter := authproxy.NewRateLimiter()
	address := netip.MustParseAddr("192.0.2.1")
	now := time.Date(2026, time.October, 29, 0, 0, 0, 0, time.UTC)

	for range 5 {
		assert.True(t, limiter.Allow(address, authproxy.LoginSubmit, now))
	}

	assert.False(t, limiter.Allow(address, authproxy.LoginSubmit, now))
	assert.True(t, limiter.Allow(address, authproxy.SessionRead, now))
	assert.True(t, limiter.Allow(netip.MustParseAddr("192.0.2.2"), authproxy.LoginSubmit, now))
	assert.False(t, limiter.Allow(address, authproxy.LoginSubmit, now.Add(1999*time.Millisecond)))
	assert.True(t, limiter.Allow(address, authproxy.LoginSubmit, now.Add(2*time.Second)))
	assert.False(t, limiter.Allow(address, authproxy.LoginSubmit, now.Add(2*time.Second)))
	assert.False(t, limiter.Allow(address, authproxy.LoginSubmit, now.Add(-time.Hour)))
	assert.False(t, limiter.Allow(address, authproxy.LoginSubmit, now.Add(3*time.Second)))
	assert.True(t, limiter.Allow(address, authproxy.LoginSubmit, now.Add(4*time.Second)))
}

func TestRateLimiterRejectsInvalidInputs(t *testing.T) {
	t.Parallel()

	limiter := authproxy.NewRateLimiter()
	now := time.Now()
	address := netip.MustParseAddr("192.0.2.1")

	assert.False(t, limiter.Allow(netip.Addr{}, authproxy.SessionRead, now))
	assert.False(t, limiter.Allow(netip.MustParseAddr("0.0.0.0"), authproxy.SessionRead, now))
	assert.False(t, limiter.Allow(netip.MustParseAddr("224.0.0.1"), authproxy.SessionRead, now))
	assert.False(t, limiter.Allow(address, 0, now))
	assert.False(t, limiter.Allow(address, 255, now))
	assert.False(t, limiter.Allow(address, authproxy.SessionRead, time.Time{}))
}

func TestRateLimiterConcurrentBudgetCannotOverspend(t *testing.T) {
	t.Parallel()

	limiter := authproxy.NewRateLimiter()
	address := netip.MustParseAddr("192.0.2.1")
	now := time.Now()

	var allowed atomic.Int32

	var workers sync.WaitGroup

	for range 100 {
		workers.Go(func() {
			if limiter.Allow(address, authproxy.FlowInit, now) {
				allowed.Add(1)
			}
		})
	}

	workers.Wait()
	assert.EqualValues(t, 10, allowed.Load())
}

func TestRateLimiterSaturationNeverResetsLiveBudgets(t *testing.T) {
	t.Parallel()

	limiter := authproxy.NewRateLimiter()
	now := time.Now()
	original := netip.MustParseAddr("10.1.0.0")

	for range 5 {
		assert.True(t, limiter.Allow(original, authproxy.LoginSubmit, now))
	}

	for index := range 256 {
		address := netip.AddrFrom4([4]byte{10, 1, 0, byte(index)})
		assert.True(t, limiter.Allow(address, authproxy.SessionRead, now))
	}

	newcomer := netip.MustParseAddr("10.2.0.1")
	assert.False(t, limiter.Allow(newcomer, authproxy.SessionRead, now))
	assert.False(t, limiter.Allow(original, authproxy.LoginSubmit, now))
	assert.False(t, limiter.Allow(newcomer, authproxy.SessionRead, now.Add(2*time.Minute-time.Nanosecond)))
	assert.True(t, limiter.Allow(newcomer, authproxy.SessionRead, now.Add(2*time.Minute)))
}

func TestRateLimiterCanonicalizesMappedIPv4(t *testing.T) {
	t.Parallel()

	limiter := authproxy.NewRateLimiter()
	now := time.Now()
	address := netip.MustParseAddr("192.0.2.1")

	for range 5 {
		assert.True(t, limiter.Allow(address, authproxy.LoginSubmit, now))
	}

	assert.False(t, limiter.Allow(netip.MustParseAddr("::ffff:192.0.2.1"), authproxy.LoginSubmit, now))
}

func TestRateLimiterEveryDeclaredBudget(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		class    authproxy.RouteClass
		burst    int
		interval time.Duration
	}{
		{name: "flow init", class: authproxy.FlowInit, burst: 10, interval: 6 * time.Second},
		{name: "login", class: authproxy.LoginSubmit, burst: 5, interval: 2 * time.Second},
		{name: "account", class: authproxy.AccountSubmit, burst: 3, interval: 6 * time.Second},
		{name: "recovery", class: authproxy.RecoverySubmit, burst: 3, interval: 6 * time.Second},
		{name: "logout", class: authproxy.LogoutSubmit, burst: 5, interval: 2 * time.Second},
		{name: "session", class: authproxy.SessionRead, burst: 20, interval: 5 * time.Millisecond},
		{name: "flow read", class: authproxy.FlowRead, burst: 20, interval: 5 * time.Millisecond},
		{name: "job submission", class: authproxy.JobSubmit, burst: 3, interval: 6 * time.Second},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			limiter := authproxy.NewRateLimiter()
			address := netip.MustParseAddr("192.0.2.1")
			now := time.Now()

			for range test.burst {
				assert.True(t, limiter.Allow(address, test.class, now))
			}

			assert.False(t, limiter.Allow(address, test.class, now))
			assert.False(t, limiter.Allow(address, test.class, now.Add(test.interval-time.Nanosecond)))
			assert.True(t, limiter.Allow(address, test.class, now.Add(test.interval)))
			assert.False(t, limiter.Allow(address, test.class, now.Add(test.interval)))

			beforeExpiry := now.Add(2*time.Minute - time.Nanosecond)

			for range test.burst {
				assert.True(t, limiter.Allow(address, test.class, beforeExpiry))
			}

			assert.False(t, limiter.Allow(address, test.class, beforeExpiry))
		})
	}
}
