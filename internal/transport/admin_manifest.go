package transport

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"io/fs"
	"path"
	"strings"
)

const (
	adminManifestName = "cms-admin.json"
	adminMaxManifest  = 128 * 1024
	adminMaxHTML      = 512 * 1024
	adminMaxEntries   = 1024
	adminMaxScripts   = 32
	adminMaxAsset     = 32 * 1024 * 1024
	adminPayloadExt   = ".txt"
)

type adminManifest struct {
	Pages  map[string]adminPage `json:"pages"`
	Assets []adminAsset         `json:"assets"`
}

type adminPage struct {
	SHA256  string   `json:"sha256"`
	Scripts []string `json:"scripts"`
}

type adminAsset struct {
	File   string `json:"file"`
	SHA256 string `json:"sha256"`
}

func loadAdminEntries(bundle fs.FS) (map[string]adminEntry, error) {
	if bundle == nil {
		return nil, errAdminBundle
	}

	body, err := boundedAdminFile(bundle, adminManifestName, adminMaxManifest)
	if err != nil {
		return nil, err
	}

	var manifest adminManifest

	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()

	err = decoder.Decode(&manifest)
	if err != nil || len(bytes.TrimSpace(body[decoder.InputOffset():])) != 0 {
		return nil, errAdminBundle
	}

	return compileAdminEntries(bundle, manifest)
}

func compileAdminEntries(bundle fs.FS, manifest adminManifest) (map[string]adminEntry, error) {
	_, root := manifest.Pages["/"]
	total := len(manifest.Pages) + len(manifest.Assets)

	if !root || len(manifest.Assets) == 0 || total > adminMaxEntries {
		return nil, errAdminBundle
	}

	entries := make(map[string]adminEntry, total)

	for route, page := range manifest.Pages {
		entry, err := compileAdminPage(bundle, route, page)
		if err != nil {
			return nil, err
		}

		entries[route] = entry
	}

	for _, asset := range manifest.Assets {
		entry, err := compileAdminAsset(bundle, asset, manifest.Pages)
		if err != nil {
			return nil, err
		}

		key := "/" + asset.File
		if _, exists := entries[key]; exists {
			return nil, errAdminBundle
		}

		entries[key] = entry
	}

	return entries, nil
}

func compileAdminPage(bundle fs.FS, route string, page adminPage) (adminEntry, error) {
	if !strings.HasPrefix(route, "/") || !strings.HasSuffix(route, "/") || len(route) > 160 {
		return adminEntry{}, errAdminBundle
	}

	file := strings.TrimPrefix(route, "/") + "index.html"
	if !adminFileName(file) || len(page.Scripts) > adminMaxScripts {
		return adminEntry{}, errAdminBundle
	}

	if !matchesAdminDigest(bundle, file, page.SHA256, adminMaxHTML) {
		return adminEntry{}, errAdminBundle
	}

	policy, err := adminPagePolicy(page.Scripts)
	if err != nil {
		return adminEntry{}, err
	}

	return adminEntry{
		file: file, cache: "no-cache", mime: "text/html; charset=utf-8", csp: policy, etag: quotedDigest(page.SHA256),
	}, nil
}

func adminPagePolicy(scripts []string) (string, error) {
	var policy strings.Builder

	policy.WriteString("default-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; " +
		"form-action 'self'; script-src 'self'")

	for _, script := range scripts {
		hash, err := base64.StdEncoding.DecodeString(script)
		if err != nil || len(hash) != sha256.Size || base64.StdEncoding.EncodeToString(hash) != script {
			return "", errAdminBundle
		}

		policy.WriteString(" 'sha256-")
		policy.WriteString(script)
		policy.WriteByte('\'')
	}

	return policy.String(), nil
}

func compileAdminAsset(bundle fs.FS, asset adminAsset, pages map[string]adminPage) (adminEntry, error) {
	file := asset.File

	mime := adminAssetMIME(path.Ext(file))
	if mime == "" || !allowedAdminAsset(file, pages) || !adminFileName(file) {
		return adminEntry{}, errAdminBundle
	}

	if !matchesAdminDigest(bundle, file, asset.SHA256, adminMaxAsset) {
		return adminEntry{}, errAdminBundle
	}

	cache := "no-cache"
	if path.Ext(file) != adminPayloadExt && fingerprintedAsset(file, asset.SHA256) {
		cache = "public, max-age=31536000, immutable"
	}

	return adminEntry{file: file, cache: cache, mime: mime, csp: "", etag: quotedDigest(asset.SHA256)}, nil
}

func allowedAdminAsset(file string, pages map[string]adminPage) bool {
	if path.Ext(file) != adminPayloadExt {
		return strings.HasPrefix(file, "_next/static/")
	}

	directory, name := path.Split(file)
	route := "/" + directory
	_, declared := pages[route]

	return declared && route != "/404/" && (name == "index.txt" ||
		(strings.HasPrefix(name, "__next.") && len(name) >= len("__next..txt")))
}

func fingerprintedAsset(file, digest string) bool {
	parts := strings.FieldsFunc(path.Base(file), func(character rune) bool {
		return character == '-' || character == '.'
	})

	for _, part := range parts {
		if len(part) >= 12 && strings.HasPrefix(digest, part) {
			return true
		}
	}

	return false
}

func adminAssetMIME(extension string) string {
	switch extension {
	case ".js":
		return "text/javascript; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case adminPayloadExt:
		return "text/x-component; charset=utf-8"
	case ".woff2":
		return "font/woff2"
	default:
		return ""
	}
}

func adminFileName(file string) bool {
	if len(file) > 240 || !fs.ValidPath(file) || file == "." {
		return false
	}

	return !strings.ContainsFunc(file, func(character rune) bool {
		const allowed = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-._/"

		return !strings.ContainsRune(allowed, character)
	})
}

func quotedDigest(digest string) string { return "\"" + digest + "\"" }

func matchesAdminDigest(bundle fs.FS, name, expected string, limit int64) bool {
	if len(expected) != sha256.Size*2 || !regularAdminFile(bundle, name, limit) {
		return false
	}

	file, err := bundle.Open(name)
	if err != nil {
		return false
	}

	defer func() { _ = file.Close() }()

	digest := sha256.New()

	read, err := io.Copy(digest, io.LimitReader(file, limit+1))

	return err == nil && read > 0 && read <= limit && hex.EncodeToString(digest.Sum(nil)) == expected
}

func regularAdminFile(bundle fs.FS, name string, limit int64) bool {
	info, err := fs.Stat(bundle, name)

	return err == nil && info.Mode().IsRegular() && info.Size() <= limit
}

func boundedAdminFile(bundle fs.FS, name string, limit int64) ([]byte, error) {
	if !regularAdminFile(bundle, name, limit) {
		return nil, errAdminBundle
	}

	file, err := bundle.Open(name)
	if err != nil {
		return nil, errAdminBundle
	}

	defer func() { _ = file.Close() }()

	body, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil || int64(len(body)) > limit {
		return nil, errAdminBundle
	}

	return body, nil
}
