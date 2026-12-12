package transport

import (
	"net/netip"
	"net/url"
	"strings"
)

func adminMediaPolicy(uploadOrigin, downloadOrigin string) (string, error) {
	upload, err := adminOriginPolicy("connect-src", uploadOrigin)
	if err != nil {
		return "", err
	}

	images, err := adminOriginPolicy("img-src", downloadOrigin)
	if err != nil {
		return "", err
	}

	return "; " + upload + " " + images, nil
}

func adminOriginPolicy(directive, origin string) (string, error) {
	if origin == "" {
		return directive + " 'self';", nil
	}

	parsed, err := url.Parse(origin)
	if err != nil || parsed.Hostname() == "" || parsed.User != nil ||
		origin != parsed.Scheme+"://"+parsed.Host || strings.ContainsFunc(origin, unsafeAdminOriginCharacter) {
		return "", errAdminBundle
	}

	if !validAdminUploadScheme(parsed) {
		return "", errAdminBundle
	}

	return directive + " 'self' " + origin + ";", nil
}

func unsafeAdminOriginCharacter(character rune) bool {
	const allowed = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789.-:[]/"

	return !strings.ContainsRune(allowed, character)
}

func validAdminUploadScheme(address *url.URL) bool {
	if address.Scheme == "https" {
		return true
	}

	ip, err := netip.ParseAddr(address.Hostname())

	return address.Scheme == "http" && err == nil && ip.IsLoopback()
}
