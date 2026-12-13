package firmware

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	ubntFWAPI        = "https://fw-update.ubnt.com/api/firmware-latest"
	maxFirmwareBytes = 64 * 1024 * 1024
)

func isOfficialFirmwareURL(u *url.URL) bool {
	if u == nil || u.Scheme != "https" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return host == "fw-download.ubnt.com" || host == "dl.ui.com"
}

type LocalFile struct {
	Filename string `json:"filename"`
	Size     int64  `json:"size"`
	Mtime    int64  `json:"mtime"`
}

type RemoteFirmware struct {
	Product     string `json:"product"`
	Platform    string `json:"platform"`
	Version     string `json:"version"`
	FileSize    int64  `json:"file_size"`
	SHA256      string `json:"sha256"`
	Created     string `json:"created"`
	DownloadURL string `json:"download_url"`
}

func ListLocal(dir string) []LocalFile {
	_ = os.MkdirAll(dir, 0o755)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return []LocalFile{}
	}
	out := make([]LocalFile, 0)
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".bin") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		out = append(out, LocalFile{
			Filename: e.Name(),
			Size:     info.Size(),
			Mtime:    info.ModTime().Unix(),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Mtime > out[j].Mtime })
	return out
}

// ManualCheck ONLY runs when explicitly invoked by a user action.
func ManualCheck(model string) ([]RemoteFirmware, error) {
	q := strings.TrimSpace(model)
	if q == "" {
		return nil, errors.New("model is required")
	}
	client := &http.Client{Timeout: 20 * time.Second}
	fetch := func(rawURL string) ([]map[string]any, error) {
		req, _ := http.NewRequest("GET", rawURL, nil)
		req.Header.Set("User-Agent", "SimpleUbiquiti-ManualCheck/1.0")
		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		var body struct {
			Embedded struct {
				Firmware []map[string]any `json:"firmware"`
			} `json:"_embedded"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			return nil, err
		}
		return body.Embedded.Firmware, nil
	}

	params := url.Values{}
	params.Add("filter", "eq~~channel~~release")
	params.Add("filter", "eq~~product~~"+q)
	list, err := fetch(ubntFWAPI + "?" + params.Encode())
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		all, err := fetch(ubntFWAPI + "?filter=eq~~channel~~release")
		if err != nil {
			return nil, err
		}
		low := strings.ReplaceAll(strings.ToLower(q), "-", "")
		for _, item := range all {
			plat := strings.ReplaceAll(strings.ToLower(fmt.Sprint(item["platform"])), "-", "")
			prod := strings.ReplaceAll(strings.ToLower(fmt.Sprint(item["product"])), "-", "")
			if strings.Contains(plat, low) || strings.Contains(prod, low) {
				list = append(list, item)
			}
		}
	}

	out := make([]RemoteFirmware, 0)
	for i, item := range list {
		if i >= 10 {
			break
		}
		dl := ""
		if links, ok := item["_links"].(map[string]any); ok {
			if data, ok := links["data"].(map[string]any); ok {
				dl, _ = data["href"].(string)
			}
		}
		var fsize int64
		if v, ok := item["file_size"].(float64); ok {
			fsize = int64(v)
		}
		out = append(out, RemoteFirmware{
			Product:     fmt.Sprint(item["product"]),
			Platform:    fmt.Sprint(item["platform"]),
			Version:     fmt.Sprint(item["version"]),
			FileSize:    fsize,
			SHA256:      fmt.Sprint(item["sha256_checksum"]),
			Created:     fmt.Sprint(item["created"]),
			DownloadURL: dl,
		})
	}
	return out, nil
}

// ManualDownload ONLY runs when explicitly invoked by a user action.
func ManualDownload(dir, rawURL, expectedSHA256 string) (*LocalFile, string, error) {
	u, err := url.Parse(rawURL)
	if err != nil || !isOfficialFirmwareURL(u) {
		return nil, "", errors.New("refusing to download from non-official host")
	}
	expectedSHA256 = strings.TrimSpace(expectedSHA256)
	if len(expectedSHA256) != 64 {
		return nil, "", errors.New("valid 64-char sha256 digest is required")
	}
	if _, err := hex.DecodeString(expectedSHA256); err != nil {
		return nil, "", errors.New("invalid hex sha256 digest")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, "", err
	}
	base := filepath.Base(u.Path)
	if !strings.HasSuffix(base, ".bin") {
		base += ".bin"
	}
	safe := sanitizeName(base)
	dest := filepath.Join(dir, safe)

	client := &http.Client{
		Timeout: 120 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("too many redirects")
			}
			if !isOfficialFirmwareURL(req.URL) {
				return fmt.Errorf("refusing redirect to non-official host %q", req.URL.Hostname())
			}
			return nil
		},
	}
	req, _ := http.NewRequest("GET", rawURL, nil)
	req.Header.Set("User-Agent", "SimpleUbiquiti-ManualDownload/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, "", fmt.Errorf("download failed: HTTP %d", resp.StatusCode)
	}

	tmp := dest + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return nil, "", err
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(resp.Body, maxFirmwareBytes+1))
	_ = f.Close()
	if err != nil {
		_ = os.Remove(tmp)
		return nil, "", err
	}
	if n > maxFirmwareBytes {
		_ = os.Remove(tmp)
		return nil, "", errors.New("firmware file exceeds maximum allowed size")
	}
	actual := hex.EncodeToString(h.Sum(nil))
	if !strings.EqualFold(actual, expectedSHA256) {
		_ = os.Remove(tmp)
		return nil, "", fmt.Errorf("sha256 mismatch: expected %s, got %s", expectedSHA256, actual)
	}
	if err := os.Rename(tmp, dest); err != nil {
		return nil, "", err
	}
	return &LocalFile{Filename: safe, Size: n, Mtime: time.Now().Unix()}, actual, nil
}

func sanitizeName(s string) string {
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-' {
			b.WriteRune(r)
		}
	}
	res := b.String()
	if res == "" || res == ".bin" {
		return "firmware.bin"
	}
	return res
}
