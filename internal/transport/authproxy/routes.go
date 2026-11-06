// Package authproxy exposes only the explicitly supported public browser identity surface.
package authproxy

import "net/http"

// RouteClass is a closed numeric abuse-control category, not a provider privilege.
type RouteClass uint8

const (
	// FlowInit creates a browser self-service flow.
	FlowInit RouteClass = 1
	// LoginSubmit submits credentials to a browser login flow.
	LoginSubmit RouteClass = 2
	// AccountSubmit changes password settings under provider session/CSRF controls.
	AccountSubmit RouteClass = 3
	// RecoverySubmit handles recovery/verification sends and code callbacks.
	RecoverySubmit RouteClass = 4
	// LogoutSubmit consumes the provider-issued browser logout nonce.
	LogoutSubmit RouteClass = 5
	// SessionRead checks the current public session.
	SessionRead RouteClass = 6
	// FlowRead reads a browser flow, public error or the single configured identity schema.
	FlowRead RouteClass = 7
	// JobSubmit meters authenticated local commands that enqueue work.
	JobSubmit RouteClass = 8
)

// Classify accepts exact public gateway paths/methods; unknown or noncanonical input fails closed.
func Classify(method, path string) (RouteClass, bool) {
	class := classForPath(path)

	var allowed bool

	switch class {
	case FlowInit, LogoutSubmit, SessionRead, FlowRead:
		allowed = method == http.MethodGet
	case LoginSubmit:
		allowed = method == http.MethodPost
	case AccountSubmit, RecoverySubmit:
		allowed = method == http.MethodGet || method == http.MethodPost
	case JobSubmit:
		return 0, false
	default:
		return 0, false
	}

	if !allowed {
		return 0, false
	}

	return class, true
}

func classForPath(path string) RouteClass {
	switch path {
	case "/auth/self-service/login/browser", "/auth/self-service/settings/browser",
		"/auth/self-service/recovery/browser", "/auth/self-service/verification/browser",
		"/auth/self-service/logout/browser":
		return FlowInit
	case "/auth/self-service/login":
		return LoginSubmit
	case "/auth/self-service/settings":
		return AccountSubmit
	case "/auth/self-service/recovery", "/auth/self-service/verification":
		return RecoverySubmit
	case "/auth/self-service/logout":
		return LogoutSubmit
	case "/auth/sessions/whoami":
		return SessionRead
	case "/auth/self-service/login/flows", "/auth/self-service/settings/flows",
		"/auth/self-service/recovery/flows", "/auth/self-service/verification/flows",
		"/auth/self-service/errors", "/auth/schemas/cms":
		return FlowRead
	default:
		return 0
	}
}
