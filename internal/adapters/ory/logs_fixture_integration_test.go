//go:build integration

package ory_test

import (
	"net/url"
	"strings"
	"sync"
)

const fixtureLogLimit = 64 * 1024

type fixtureLogs struct {
	mutex sync.Mutex
	data  []byte
}

func (logs *fixtureLogs) Write(data []byte) (int, error) {
	logs.mutex.Lock()
	defer logs.mutex.Unlock()

	remaining := fixtureLogLimit - len(logs.data)
	if remaining > 0 {
		logs.data = append(logs.data, data[:min(len(data), remaining)]...)
	}

	return len(data), nil
}

// startupDiagnostic is used only before identities/sessions exist; runtime secrets are removed.
func (logs *fixtureLogs) startupDiagnostic(environment []string) string {
	logs.mutex.Lock()
	defer logs.mutex.Unlock()

	result := string(logs.data)

	for _, entry := range environment {
		key, value, found := strings.Cut(entry, "=")
		if !found {
			continue
		}

		if key == "DSN" {
			result = redactFixtureDSN(result, value)
		} else if strings.HasPrefix(key, "SECRETS_") {
			result = strings.ReplaceAll(result, value, "[redacted]")
		}
	}

	return strings.ReplaceAll(result, "noreply@example.test", "[redacted]")
}

func redactFixtureDSN(text, address string) string {
	result := strings.ReplaceAll(text, address, "[redacted]")

	parsed, err := url.Parse(address)
	if err != nil || parsed.User == nil {
		return result
	}

	password, found := parsed.User.Password()
	if found && password != "" {
		result = strings.ReplaceAll(result, password, "[redacted]")
	}

	return result
}

func (logs *fixtureLogs) contains(value string) bool {
	logs.mutex.Lock()
	defer logs.mutex.Unlock()

	return strings.Contains(string(logs.data), value)
}

func (logs *fixtureLogs) size() int {
	logs.mutex.Lock()
	defer logs.mutex.Unlock()

	return len(logs.data)
}
