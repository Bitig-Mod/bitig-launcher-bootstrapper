package app

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/data/binding"
)

func setStatus(s binding.String, msg string) {
	fyne.Do(func() { s.Set(msg) })
}

func setProg(p binding.Float, v float64) {
	fyne.Do(func() { p.Set(v) })
}

func runPipeline(a fyne.App, w fyne.Window, iconImg *canvas.Image, headerName binding.String, dest string, status binding.String, prog binding.Float, quit func()) {
	raw, err := loadManifestBytes()
	if err != nil {
		setStatus(status, fmt.Sprintf("config: %v", err))
		return
	}
	var m manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		setStatus(status, fmt.Sprintf("config: %v", err))
		return
	}
	title := strings.TrimSpace(m.DisplayName)
	if title == "" {
		title = bootstrapperName
	}
	fyne.Do(func() {
		w.SetTitle(fmt.Sprintf("%s — Bootstrap v%s", title, bootstrapperVersion))
		headerName.Set(title)
	})
	iconURL := strings.TrimSpace(m.IconURL)
	if iconURL != "" {
		res, err := fetchPNGIcon(iconURL)
		if err == nil && res != nil {
			fyne.Do(func() {
				a.SetIcon(res)
				w.SetIcon(res)
				iconImg.Image = nil
				iconImg.Resource = res
				iconImg.Refresh()
			})
		}
	}
	key := platformKey()
	spec, ok := lookupPlatformSpec(m.Platforms, key)
	if !ok {
		setStatus(status, fmt.Sprintf("unsupported platform: %s (manifest keys: %s)", key, platformKeysJoined(m.Platforms)))
		return
	}
	urlStr := strings.TrimSpace(spec.DownloadURL)
	if urlStr == "" {
		setStatus(status, "missing downloadUrl for this platform")
		return
	}
	u, err := url.Parse(urlStr)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		setStatus(status, "downloadUrl must be https")
		return
	}
	execRel := strings.TrimSpace(spec.Executable)
	if execRel == "" {
		setStatus(status, "missing executable for this platform")
		return
	}

	normDest, err := normalizeInstallRoot(dest)
	if err != nil {
		setStatus(status, fmt.Sprintf("path: %v", err))
		return
	}
	dest = normDest

	if err := os.MkdirAll(dest, 0o755); err != nil {
		setStatus(status, fmt.Sprintf("mkdir: %v", err))
		return
	}

	if tryLaunchInstalled(dest, strings.TrimSpace(m.LauncherVersion), execRel, status) {
		quit()
		return
	}

	setStatus(status, "Downloading…")
	prog.Set(0)
	if err := downloadInstallLaunch(urlStr, spec, dest, execRel, strings.TrimSpace(m.LauncherVersion), status, prog); err != nil {
		setStatus(status, err.Error())
		return
	}
	quit()
}

func tryLaunchInstalled(dest, launcherVer, execRel string, status binding.String) bool {
	if launcherVer == "" {
		return false
	}
	b, err := os.ReadFile(filepath.Join(dest, versionMarker))
	if err != nil || strings.TrimSpace(string(b)) != launcherVer {
		return false
	}
	exePath, err := resolveExecutablePath(dest, execRel)
	if err != nil {
		return false
	}
	if _, err := os.Stat(exePath); err != nil {
		return false
	}
	setStatus(status, "Starting…")
	if err := launchPath(dest, exePath, execRel); err != nil {
		setStatus(status, fmt.Sprintf("launch: %v", err))
		return true
	}
	return true
}
