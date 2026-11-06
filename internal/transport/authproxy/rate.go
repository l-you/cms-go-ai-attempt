package authproxy

import (
	"net/http"
	"net/netip"
	"sync"
	"time"
)

const (
	maximumRatePeers = 256
	ratePeerIdle     = 2 * time.Minute
)

type ratePeer struct {
	seen    time.Time
	buckets [JobSubmit]rateBucket
}

// RateLimiter owns bounded process-local peer quotas. It never trusts forwarded IP headers.
type RateLimiter struct {
	mutex sync.Mutex
	peers map[netip.Addr]*ratePeer
}

// NewRateLimiter creates an empty bounded quota registry.
func NewRateLimiter() *RateLimiter {
	return &RateLimiter{mutex: sync.Mutex{}, peers: make(map[netip.Addr]*ratePeer)}
}

// Allow consumes one token for a peer and route class at the caller's trusted monotonic time.
func (limiter *RateLimiter) Allow(address netip.Addr, class RouteClass, now time.Time) bool {
	address = address.Unmap().WithZone("")
	if !validRatePeer(address, now) {
		return false
	}

	if class < FlowInit || class > JobSubmit {
		return false
	}

	policy, valid := rateBudget(class)
	if !valid {
		return false
	}

	limiter.mutex.Lock()
	defer limiter.mutex.Unlock()

	if limiter.peers == nil {
		limiter.peers = make(map[netip.Addr]*ratePeer)
	}

	peer := limiter.peer(address, now)
	if peer == nil {
		return false
	}

	return peer.buckets[class-1].take(policy, now)
}

func validRatePeer(address netip.Addr, now time.Time) bool {
	return address.IsValid() && !address.IsUnspecified() && !address.IsMulticast() && !now.IsZero()
}

func (limiter *RateLimiter) peer(address netip.Addr, now time.Time) *ratePeer {
	peer := limiter.peers[address]
	if peer != nil && now.Sub(peer.seen) < ratePeerIdle {
		if now.After(peer.seen) {
			peer.seen = now
		}

		return peer
	}

	for key, existing := range limiter.peers {
		if now.Sub(existing.seen) >= ratePeerIdle {
			delete(limiter.peers, key)
		}
	}

	if len(limiter.peers) >= maximumRatePeers {
		return nil
	}

	var fresh ratePeer

	fresh.seen = now
	limiter.peers[address] = &fresh

	return &fresh
}

func (gateway *Handler) ratePolicy(request *http.Request, class RouteClass) int {
	peer, err := netip.ParseAddrPort(request.RemoteAddr)
	if err != nil {
		return http.StatusBadRequest
	}

	if !gateway.limiter.Allow(peer.Addr(), class, time.Now()) {
		return http.StatusTooManyRequests
	}

	return 0
}
