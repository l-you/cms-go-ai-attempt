// Package idnahost adapts validated international DNS names to ASCII using UTS 46.
package idnahost

import "golang.org/x/net/idna"

// ASCII maps and validates one DNS host using nontransitional UTS 46 lookup rules.
func ASCII(host string) (string, bool) {
	profile := idna.New(idna.MapForLookup(), idna.BidiRule(), idna.VerifyDNSLength(true), idna.Transitional(false))

	mapped, err := profile.ToASCII(host)
	if err != nil {
		return "", false
	}

	return mapped, true
}
