package app

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

type manifest struct {
	LauncherVersion string                  `json:"launcherVersion"`
	DisplayName     string                  `json:"displayName"`
	IconURL         string                  `json:"iconUrl"`
	Platforms       map[string]platformSpec `json:"platforms"`
}

type platformSpec struct {
	DownloadURL   string `json:"downloadUrl"`
	PackageFormat string `json:"packageFormat"`
	Executable    string `json:"executable"`
	SHA256        string `json:"sha256"`
}

func loadManifestBytes() ([]byte, error) {
	u := strings.TrimSpace(defaultManifestURL)
	if u != "" {
		parsed, err := url.Parse(u)
		if err != nil || parsed.Scheme != "https" || parsed.Host == "" {
			return nil, fmt.Errorf("invalid defaultManifestURL")
		}
		client := &http.Client{Timeout: 45 * time.Second}
		req, err := http.NewRequest(http.MethodGet, u, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
		resp, err := client.Do(req)
		if err == nil && resp.StatusCode >= 200 && resp.StatusCode < 300 {
			body, readErr := io.ReadAll(resp.Body)
			resp.Body.Close()
			if readErr == nil {
				return sliceJSONObject(body), nil
			}
		} else if resp != nil {
			resp.Body.Close()
		}
	}
	var paths []string
	paths = append(paths, filepath.Join("..", "bitig-launcher", "config", defaultManifestFile))
	paths = append(paths, filepath.Join("..", "mc_ui", "config", defaultManifestFile))
	if exe, err := os.Executable(); err == nil {
		if resolved, err := filepath.EvalSymlinks(exe); err == nil {
			exe = resolved
		}
		paths = append(paths, filepath.Join(filepath.Dir(exe), defaultManifestFile))
	}
	paths = append(paths, filepath.Join(".", defaultManifestFile))
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		return sliceJSONObject(b), nil
	}
	if u == "" {
		return nil, fmt.Errorf("missing %s (remote URL empty and no local file)", defaultManifestFile)
	}
	return nil, fmt.Errorf("manifest fetch failed and no local %s", defaultManifestFile)
}

func sliceJSONObject(raw []byte) []byte {
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
	s := strings.TrimSpace(string(raw))
	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")
	if start < 0 || end <= start {
		return raw
	}
	return []byte(s[start : end+1])
}

func googleDriveFileDirectURL(raw string) string {
	s := strings.TrimSpace(raw)
	if !strings.Contains(s, "drive.google.com") {
		return s
	}
	if strings.Contains(s, "uc?export=download") && strings.Contains(s, "id=") {
		return s
	}
	const marker = "/file/d/"
	i := strings.Index(s, marker)
	if i < 0 {
		return s
	}
	rest := s[i+len(marker):]
	j := strings.IndexByte(rest, '/')
	id := strings.TrimSpace(rest)
	if j >= 0 {
		id = strings.TrimSpace(rest[:j])
	}
	if id == "" {
		return s
	}
	return "https://drive.google.com/uc?export=download&id=" + id
}

func normalizePlatformMap(m map[string]platformSpec) map[string]platformSpec {
	if m == nil {
		return nil
	}
	out := make(map[string]platformSpec, len(m))
	for k, v := range m {
		nk := strings.TrimSpace(k)
		nk = strings.TrimPrefix(nk, "\ufeff")
		nk = strings.ToLower(nk)
		if nk != "" {
			out[nk] = v
		}
	}
	return out
}

func lookupPlatformSpec(m map[string]platformSpec, osKey string) (platformSpec, bool) {
	norm := normalizePlatformMap(m)
	candidates := []string{strings.ToLower(osKey)}
	switch osKey {
	case "windows":
		candidates = append(candidates, "win32", "win")
	case "linux":
		candidates = append(candidates, "gnu")
	case "macos":
		candidates = append(candidates, "darwin", "osx", "mac", "macosx")
	}
	for _, c := range candidates {
		if spec, ok := norm[c]; ok {
			return spec, true
		}
	}
	return platformSpec{}, false
}

func platformKeysJoined(m map[string]platformSpec) string {
	norm := normalizePlatformMap(m)
	if len(norm) == 0 {
		return "none"
	}
	keys := make([]string, 0, len(norm))
	for k := range norm {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return strings.Join(keys, ", ")
}

func platformKey() string {
	switch runtime.GOOS {
	case "windows":
		return "windows"
	case "linux":
		return "linux"
	case "darwin":
		return "macos"
	default:
		return runtime.GOOS
	}
}
