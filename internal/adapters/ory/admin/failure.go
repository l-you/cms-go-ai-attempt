package admin

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/RevoTale/cms-go/internal/application"
)

func responseFailure(ctx context.Context, response *http.Response, method string) error {
	status := response.StatusCode
	if status < http.StatusBadRequest || status >= http.StatusInternalServerError {
		return nil
	}

	if status == http.StatusNotFound && (method == http.MethodGet || method == http.MethodPatch) {
		return nil
	}

	evidence := application.IdentityFailureEvidence{
		Kind: application.IdentityRejected, RetryAfter: 0, RetryAllowed: false,
	}
	cause := errProvider

	if status == http.StatusTooManyRequests {
		evidence.Kind = application.IdentityRetryable
		evidence.RetryAfter, evidence.RetryAllowed = retryAfter(response.Header.Values("Retry-After"), time.Now())
	}

	if status == http.StatusConflict {
		cause = application.ErrIdentityCommandConflict
	}

	return classifiedUnavailable(ctx, evidence, cause)
}

func retryAfter(values []string, now time.Time) (time.Duration, bool) {
	if len(values) == 0 {
		return 0, true
	}

	if len(values) != 1 {
		return 0, false
	}

	raw := strings.Trim(values[0], " \t")
	if raw == "" {
		return 0, false
	}

	if raw[0] >= '0' && raw[0] <= '9' {
		const maximumSeconds = uint64((1<<63 - 1) / int64(time.Second))

		seconds, err := strconv.ParseUint(raw, 10, 64)
		if err != nil || seconds > maximumSeconds {
			return 0, false
		}

		return time.Duration(seconds) * time.Second, true
	}

	return retryDate(raw, now)
}

func retryDate(raw string, now time.Time) (time.Duration, bool) {
	date, err := http.ParseTime(raw)
	if err != nil {
		return 0, false
	}

	if !date.After(now) {
		return 0, true
	}

	delay := date.Sub(now)
	if !now.Add(delay).Equal(date) {
		return 0, false
	}

	return delay, true
}
