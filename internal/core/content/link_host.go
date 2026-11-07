package content

import (
	"net"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
)

func canonicalExternalLinkHost(parsed *url.URL) (string, bool) {
	host := strings.ToLower(parsed.Hostname())

	address, err := netip.ParseAddr(host)
	if err == nil {
		if address.Zone() != "" {
			return "", false
		}

		host = address.String()
	} else if !validExternalLinkDNS(host) {
		return "", false
	}

	port := parsed.Port()
	if port != "" {
		number, err := strconv.ParseUint(port, 10, 16)
		if err != nil || number == 0 {
			return "", false
		}

		const httpsPort = 443

		if number == httpsPort {
			port = ""
		} else {
			port = strconv.FormatUint(number, 10)
		}
	}

	if port != "" {
		return net.JoinHostPort(host, port), true
	}

	if address.Is6() {
		return "[" + host + "]", true
	}

	return host, true
}

func validExternalLinkDNS(host string) bool {
	const maxDNSBytes = 253

	host = strings.TrimSuffix(host, ".")
	if host == "" || len(host) > maxDNSBytes {
		return false
	}

	for label := range strings.SplitSeq(host, ".") {
		if !validExternalLinkLabel(label) {
			return false
		}
	}

	return true
}

func validExternalLinkLabel(label string) bool {
	const maxLabelBytes = 63

	if label == "" || len(label) > maxLabelBytes || label[0] == '-' || label[len(label)-1] == '-' {
		return false
	}

	for _, character := range label {
		if !externalLinkDNSCharacter(character) {
			return false
		}
	}

	return true
}

func externalLinkDNSCharacter(character rune) bool {
	return character >= 'a' && character <= 'z' || character >= '0' && character <= '9' || character == '-'
}
