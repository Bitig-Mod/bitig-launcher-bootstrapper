package app

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"fyne.io/fyne/v2/data/binding"
)

func winLongPath(abs string) string {
	if runtime.GOOS != "windows" {
		return abs
	}
	if strings.HasPrefix(abs, `\\?\`) || strings.HasPrefix(abs, `\\.\`) {
		return abs
	}
	abs = filepath.Clean(abs)
	if len(abs) >= 2 && abs[0] == '\\' && abs[1] == '\\' {
		return `\\?\UNC\` + abs[2:]
	}
	if len(abs) >= 2 && abs[1] == ':' {
		return `\\?\` + abs
	}
	return abs
}

func normalizeInstallRoot(dest string) (string, error) {
	abs, err := filepath.Abs(dest)
	if err != nil {
		return "", err
	}
	if runtime.GOOS == "windows" {
		return winLongPath(abs), nil
	}
	return abs, nil
}

func downloadInstallLaunch(rawURL string, spec platformSpec, dest, execRel, launcherVer string, status binding.String, prog binding.Float) error {
	client := &http.Client{Timeout: 0}
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return fmt.Errorf("request: %w", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("download: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	total := resp.ContentLength
	pathForExt := rawURL
	if u, err := url.Parse(rawURL); err == nil && u.Path != "" {
		pathForExt = u.Path
	}
	format := strings.ToLower(strings.TrimSpace(spec.PackageFormat))
	isZip := format == "zip" || strings.HasSuffix(strings.ToLower(pathForExt), ".zip")
	launchBase := filepath.Base(filepath.FromSlash(execRel))
	var outPath string
	if isZip {
		outPath = filepath.Join(dest, ".download.zip")
	} else {
		outPath = filepath.Join(dest, launchBase)
	}
	tmp := outPath + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return fmt.Errorf("create: %w", err)
	}
	var written int64
	buf := make([]byte, 256*1024)
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			_, werr := f.Write(buf[:n])
			if werr != nil {
				f.Close()
				os.Remove(tmp)
				return fmt.Errorf("write: %w", werr)
			}
			written += int64(n)
			if total > 0 {
				setProg(prog, float64(written)/float64(total))
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			f.Close()
			os.Remove(tmp)
			return fmt.Errorf("read: %w", rerr)
		}
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("close: %w", err)
	}
	if err := os.Rename(tmp, outPath); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("rename: %w", err)
	}
	if total <= 0 {
		setProg(prog, 1)
	}
	if err := verifySHA256(outPath, spec.SHA256); err != nil {
		os.Remove(outPath)
		return err
	}
	if isZip {
		setStatus(status, "Extracting…")
		if err := unzip(outPath, dest); err != nil {
			return fmt.Errorf("unzip: %w", err)
		}
		_ = os.Remove(outPath)
	}
	exePath, err := resolveExecutablePath(dest, execRel)
	if err != nil {
		return err
	}
	if _, err := os.Stat(exePath); err != nil {
		return fmt.Errorf("executable missing after install: %w", err)
	}
	setStatus(status, "Starting…")
	if err := launchPath(dest, exePath, execRel); err != nil {
		return fmt.Errorf("launch: %w", err)
	}
	if launcherVer != "" {
		_ = os.WriteFile(filepath.Join(dest, versionMarker), []byte(launcherVer), 0o644)
	}
	setStatus(status, "Started")
	return nil
}

func verifySHA256(path, wantHex string) error {
	wantHex = strings.TrimSpace(strings.ToLower(wantHex))
	if wantHex == "" {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(data)
	got := hex.EncodeToString(sum[:])
	if got != wantHex {
		return fmt.Errorf("sha256 mismatch")
	}
	return nil
}

func resolveExecutablePath(dest, execRel string) (string, error) {
	rel := filepath.FromSlash(strings.TrimSpace(execRel))
	if rel == "" {
		return "", fmt.Errorf("empty executable")
	}
	p := filepath.Join(dest, rel)
	if fi, err := os.Stat(p); err == nil {
		if runtime.GOOS == "darwin" && strings.HasSuffix(strings.ToLower(p), ".app") && fi.IsDir() {
			return filepath.Abs(p)
		}
		if !fi.IsDir() {
			return filepath.Abs(p)
		}
	}
	base := filepath.Base(rel)
	found, err := findExe(dest, base)
	if err != nil {
		return "", fmt.Errorf("find %s: %w", base, err)
	}
	return filepath.Abs(found)
}

func launchPath(destRoot, absExecPath, execRel string) error {
	if runtime.GOOS == "darwin" && strings.HasSuffix(strings.ToLower(absExecPath), ".app") {
		return startMacApp(absExecPath)
	}
	if runtime.GOOS != "windows" {
		_ = os.Chmod(absExecPath, 0o755)
	}
	return startDetached(absExecPath, destRoot)
}

func zipNameDepth(name string) int {
	n := strings.TrimSuffix(name, "/")
	if n == "" {
		return 0
	}
	return strings.Count(n, "/")
}

func sortZipFilesForExtract(files []*zip.File) {
	sort.Slice(files, func(i, j int) bool {
		a, b := files[i], files[j]
		aDir := a.FileInfo().IsDir()
		bDir := b.FileInfo().IsDir()
		if aDir != bDir {
			return aDir
		}
		da := zipNameDepth(a.Name)
		db := zipNameDepth(b.Name)
		if da != db {
			return da < db
		}
		return a.Name < b.Name
	})
}

func mkdirChainRemoveBlockingFiles(base, absDir string) error {
	rel, err := filepath.Rel(base, absDir)
	if err != nil || strings.HasPrefix(rel, "..") {
		return fmt.Errorf("path escape: %s", absDir)
	}
	cur := base
	if rel == "." || rel == "" {
		return nil
	}
	for _, seg := range strings.Split(rel, string(filepath.Separator)) {
		if seg == "" {
			continue
		}
		next := filepath.Join(cur, seg)
		fi, err := os.Lstat(next)
		if os.IsNotExist(err) {
			if err := os.Mkdir(next, 0o755); err != nil {
				return fmt.Errorf("mkdir %s: %w", next, err)
			}
			cur = next
			continue
		}
		if err != nil {
			return err
		}
		if fi.IsDir() {
			cur = next
			continue
		}
		if err := os.Remove(next); err != nil {
			return fmt.Errorf("remove blocking file %s: %w", next, err)
		}
		if err := os.Mkdir(next, 0o755); err != nil {
			return fmt.Errorf("mkdir %s: %w", next, err)
		}
		cur = next
	}
	return nil
}

func unzip(src, dst string) error {
	base, err := filepath.Abs(dst)
	if err != nil {
		return err
	}
	if runtime.GOOS == "windows" {
		base = winLongPath(base)
	}
	r, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer r.Close()
	files := append([]*zip.File(nil), r.File...)
	sortZipFilesForExtract(files)
	for _, zf := range files {
		name := strings.TrimPrefix(filepath.FromSlash(zf.Name), string(filepath.Separator))
		if name == "" {
			continue
		}
		p := filepath.Join(base, name)
		rel, err := filepath.Rel(base, p)
		if err != nil || strings.HasPrefix(rel, "..") {
			return fmt.Errorf("zip path escapes: %s", zf.Name)
		}
		if zf.FileInfo().IsDir() {
			if err := mkdirChainRemoveBlockingFiles(base, p); err != nil {
				return fmt.Errorf("mkdir %s: %w", p, err)
			}
			continue
		}
		if err := mkdirChainRemoveBlockingFiles(base, filepath.Dir(p)); err != nil {
			return fmt.Errorf("mkdir %s: %w", filepath.Dir(p), err)
		}
		rc, err := zf.Open()
		if err != nil {
			return err
		}
		out, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, zf.Mode())
		if err != nil {
			rc.Close()
			return fmt.Errorf("create %s: %w", p, err)
		}
		_, err = io.Copy(out, rc)
		rc.Close()
		out.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

var errFoundExe = errors.New("found")

func findExe(root, name string) (string, error) {
	var hit string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if strings.EqualFold(d.Name(), name) {
			hit = path
			return errFoundExe
		}
		return nil
	})
	if err != nil && !errors.Is(err, errFoundExe) {
		return "", err
	}
	if hit == "" {
		return "", fmt.Errorf("not found")
	}
	return hit, nil
}
