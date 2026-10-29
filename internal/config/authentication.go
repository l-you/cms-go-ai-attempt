package config

import (
	"net"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Authentication contains only canonical browser and public-provider origins, never an Admin URL.
type Authentication struct {
	PublicOrigin    string
	OryPublicOrigin string
	Timeout         time.Duration
}

func parseAuthentication(values map[string]string, mode Environment, origins []string) (Authentication, error) {
	const (
		defaultTimeout = 2 * time.Second
		maximumTimeout = 5 * time.Second
	)

	public, valid := authenticationOrigin(values["CMS_PUBLIC_ORIGIN"], mode)
	if !valid || !slices.Contains(origins, values["CMS_PUBLIC_ORIGIN"]) || !cookieOrigin(public) {
		return Authentication{}, fieldError("CMS_PUBLIC_ORIGIN")
	}

	upstream, valid := authenticationOrigin(values["CMS_ORY_PUBLIC_ORIGIN"], Test)
	if !valid || upstream.String() == public.String() {
		return Authentication{}, fieldError("CMS_ORY_PUBLIC_ORIGIN")
	}

	timeout, err := deadline(values, "CMS_ORY_TIMEOUT", defaultTimeout)
	if err != nil || timeout > maximumTimeout {
		return Authentication{}, fieldError("CMS_ORY_TIMEOUT")
	}

	return Authentication{PublicOrigin: public.String(), OryPublicOrigin: upstream.String(), Timeout: timeout}, nil
}

func authenticationOrigin(text string, mode Environment) (*url.URL, bool) {
	value, err := url.Parse(text)
	if err != nil || !validOrigin(value, text, mode) {
		return nil, false
	}

	host := value.Hostname()
	if !canonicalHostname(host) || !canonicalPort(value.Port(), value.Scheme) {
		return nil, false
	}

	authority := host
	if strings.Contains(host, ":") {
		authority = "[" + host + "]"
	}

	if value.Port() != "" {
		authority = net.JoinHostPort(host, value.Port())
	}

	return value, value.Host == authority
}

func canonicalHostname(host string) bool {
	const maximumHostnameBytes = 253

	address, err := netip.ParseAddr(host)
	if err == nil {
		return !address.Is4In6() && address.Zone() == "" && address.String() == host
	}

	if host == "" || len(host) > maximumHostnameBytes || browserNumericHostname(host) {
		return false
	}

	for label := range strings.SplitSeq(host, ".") {
		if !canonicalDNSLabel(label) {
			return false
		}
	}

	return true
}

func canonicalDNSLabel(label string) bool {
	const maximumLabelBytes = 63

	if label == "" || len(label) > maximumLabelBytes || label[0] == '-' || label[len(label)-1] == '-' {
		return false
	}

	for _, character := range label {
		if !canonicalHostnameCharacter(character) {
			return false
		}
	}

	return true
}

func canonicalPort(text, scheme string) bool {
	const (
		httpPort  = 80
		httpsPort = 443
		portBits  = 16
	)

	if text == "" {
		return true
	}

	value, err := strconv.ParseUint(text, 10, portBits)
	if err != nil || value == 0 || strconv.FormatUint(value, 10) != text {
		return false
	}

	return (scheme != schemeHTTP || value != httpPort) && (scheme != schemeHTTPS || value != httpsPort)
}

func cookieOrigin(value *url.URL) bool {
	if value.Scheme == schemeHTTPS || value.Hostname() == "localhost" {
		return true
	}

	address, err := netip.ParseAddr(value.Hostname())

	return err == nil && address.IsLoopback()
}

func canonicalHostnameCharacter(character rune) bool {
	return character >= 'a' && character <= 'z' || character >= '0' && character <= '9' || character == '-'
}

// DNS names ending in a number use WHATWG IPv4 parsing, which may change the browser origin.
func browserNumericHostname(host string) bool {
	label := host[strings.LastIndexByte(host, '.')+1:]
	hexadecimal := strings.HasPrefix(label, "0x")

	if hexadecimal {
		label = strings.TrimPrefix(label, "0x")
	}

	for _, character := range label {
		digit := character >= '0' && character <= '9'

		hexLetter := hexadecimal && character >= 'a' && character <= 'f'

		if !digit && !hexLetter {
			return false
		}
	}

	return true
}
