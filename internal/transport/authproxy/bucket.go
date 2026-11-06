package authproxy

import "time"

const (
	flowInitBurst   uint16 = 10
	credentialBurst uint16 = 5
	recoveryBurst   uint16 = 3
	readBurst       uint16 = 20
)

const (
	tenPerMinuteInterval        = 6 * time.Second
	thirtyPerMinuteInterval     = 2 * time.Second
	twoHundredPerSecondInterval = 5 * time.Millisecond
)

type bucketPolicy struct {
	burst    uint16
	interval time.Duration
}

type rateBucket struct {
	refreshed   time.Time
	available   int64
	initialized bool
}

func (bucket *rateBucket) take(policy bucketPolicy, now time.Time) bool {
	if !bucket.initialized {
		bucket.refreshed, bucket.available, bucket.initialized = now, int64(policy.burst), true
	}

	elapsed := now.Sub(bucket.refreshed)
	if elapsed >= policy.interval {
		added := int64(elapsed / policy.interval)
		room := int64(policy.burst) - bucket.available

		if added >= room {
			bucket.available, bucket.refreshed = int64(policy.burst), now
		} else {
			bucket.available += added
			bucket.refreshed = bucket.refreshed.Add(time.Duration(added * int64(policy.interval)))
		}
	}

	if bucket.available == 0 {
		return false
	}

	bucket.available--

	return true
}

func rateBudget(class RouteClass) (bucketPolicy, bool) {
	switch class {
	case FlowInit:
		return bucketPolicy{burst: flowInitBurst, interval: tenPerMinuteInterval}, true
	case LoginSubmit, LogoutSubmit:
		return bucketPolicy{burst: credentialBurst, interval: thirtyPerMinuteInterval}, true
	case AccountSubmit, RecoverySubmit, JobSubmit:
		return bucketPolicy{burst: recoveryBurst, interval: tenPerMinuteInterval}, true
	case SessionRead, FlowRead:
		return bucketPolicy{burst: readBurst, interval: twoHundredPerSecondInterval}, true
	default:
		return bucketPolicy{burst: 0, interval: 0}, false
	}
}
