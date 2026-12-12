package store

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type LiveClient struct {
	MAC        string  `json:"mac"`
	IP         string  `json:"ip"`
	Hostname   string  `json:"hostname"`
	ESSID      string  `json:"essid"`
	Band       string  `json:"band"`
	Channel    int     `json:"channel"`
	Proto      string  `json:"proto"`
	Signal     int     `json:"signal"`
	TxRateMbps float64 `json:"tx_rate_mbps"`
	RxRateMbps float64 `json:"rx_rate_mbps"`
	TxBytes    int64   `json:"tx_bytes"`
	RxBytes    int64   `json:"rx_bytes"`
	Uptime     int64   `json:"uptime"`
}

type LiveMetrics struct {
	CPU      string       `json:"cpu"`
	Mem      string       `json:"mem"`
	Uptime   int64        `json:"uptime"`
	Locating bool         `json:"locating"`
	Channels []string     `json:"channels"`
	Clients  []LiveClient `json:"clients"`
}

type Device struct {
	MAC               string       `json:"mac"`
	Name              string       `json:"name"`
	Model             string       `json:"model"`
	ModelDisplay      string       `json:"model_display"`
	IP                string       `json:"ip"`
	Version           string       `json:"version"`
	AuthKey           string       `json:"auth_key"`
	UseAESGCM         bool         `json:"use_aes_gcm"`
	Adopted           bool         `json:"adopted"`
	CfgVersion        string       `json:"cfgversion"`
	DesiredCfgVersion string       `json:"desired_cfgversion"`
	LEDEnabled        bool         `json:"led_enabled"`
	LEDColor          string       `json:"led_color"`
	LEDBrightness     int          `json:"led_brightness"`
	Channel2G         int          `json:"channel_2g"`
	Channel5G         int          `json:"channel_5g"`
	TxPower2G         string       `json:"txpower_2g"`
	TxPower5G         string       `json:"txpower_5g"`
	LastSeen          int64        `json:"last_seen"`
	Live              *LiveMetrics `json:"-"`
}

type WLAN struct {
	ID         int    `json:"id"`
	SSID       string `json:"ssid"`
	Passphrase string `json:"passphrase"`
	Band       string `json:"band"`
	Enabled    bool   `json:"enabled"`
	Hidden     bool   `json:"hidden"`
	WPA3       bool   `json:"wpa3"`
}

type ClientAlias struct {
	Alias string `json:"alias"`
	Note  string `json:"note"`
}

type Settings struct {
	CountryCode    string `json:"country_code"`
	Timezone       string `json:"timezone"`
	SSHUsername    string `json:"ssh_username"`
	SSHSHA512      string `json:"ssh_sha512passwd"`
	InformInterval int    `json:"inform_interval"`
}

type State struct {
	Devices       map[string]*Device     `json:"devices"`
	WLANs         []WLAN                 `json:"wlans"`
	NextWLANID    int                    `json:"next_wlan_id"`
	ClientAliases map[string]ClientAlias `json:"client_aliases"`
	Settings      Settings               `json:"settings"`
}

type Store struct {
	mu       sync.RWMutex
	path     string // lives in /tmp (tmpfs RAM)
	state    State
	commands map[string][]map[string]any
}

func Open(path string) (*Store, error) {
	s := &Store{
		path:     path,
		commands: make(map[string][]map[string]any),
	}
	if path != "" {
		if data, err := os.ReadFile(path); err == nil {
			_ = json.Unmarshal(data, &s.state)
		}
	}
	s.ensureDefaults()
	_ = s.saveLocked()
	return s, nil
}

func (s *Store) ensureDefaults() {
	if s.state.Devices == nil {
		s.state.Devices = make(map[string]*Device)
	}
	if s.state.ClientAliases == nil {
		s.state.ClientAliases = make(map[string]ClientAlias)
	}
	if s.state.Settings.CountryCode == "" {
		s.state.Settings.CountryCode = "156"
	}
	if s.state.Settings.Timezone == "" {
		s.state.Settings.Timezone = "CST-8"
	}
	if s.state.Settings.SSHUsername == "" {
		s.state.Settings.SSHUsername = "ubnt"
	}
	if s.state.Settings.InformInterval <= 0 {
		s.state.Settings.InformInterval = 15
	}
	if s.state.NextWLANID <= 0 {
		s.state.NextWLANID = 1
	}
}

func (s *Store) saveLocked() error {
	if s.path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	raw, err := json.Marshal(&s.state)
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func extractLiveMetrics(payload map[string]any) *LiveMetrics {
	lm := &LiveMetrics{}
	if ss, ok := payload["system-stats"].(map[string]any); ok {
		lm.CPU, _ = ss["cpu"].(string)
		lm.Mem, _ = ss["mem"].(string)
	}
	if u, ok := payload["uptime"].(float64); ok {
		lm.Uptime = int64(u)
	}
	lm.Locating, _ = payload["locating"].(bool)

	chSet := map[string]bool{}
	if vaps, ok := payload["vap_table"].([]any); ok {
		for _, vi := range vaps {
			v, ok := vi.(map[string]any)
			if !ok {
				continue
			}
			essid, _ := v["essid"].(string)
			radio, _ := v["radio"].(string)
			band := radio
			shortBand := radio
			if radio == "na" {
				band = "5 GHz"
				shortBand = "5G"
			} else if radio == "ng" {
				band = "2.4 GHz"
				shortBand = "2.4G"
			}
			var ch int
			if cf, ok := v["channel"].(float64); ok && cf > 0 {
				ch = int(cf)
				chSet[fmt.Sprintf("%s:ch%d", shortBand, ch)] = true
			}
			if stas, ok := v["sta_table"].([]any); ok {
				for _, si := range stas {
					st, ok := si.(map[string]any)
					if !ok {
						continue
					}
					proto := "802.11a/g"
					if b, _ := st["is_11ax"].(bool); b {
						proto = "Wi-Fi 6 (ax)"
					} else if b, _ := st["is_11ac"].(bool); b {
						proto = "Wi-Fi 5 (ac)"
					} else if b, _ := st["is_11n"].(bool); b {
						proto = "Wi-Fi 4 (n)"
					}
					txRate, _ := st["tx_rate"].(float64)
					rxRate, _ := st["rx_rate"].(float64)
					txBytes, _ := st["tx_bytes"].(float64)
					rxBytes, _ := st["rx_bytes"].(float64)
					cUptime, _ := st["uptime"].(float64)
					sig, _ := st["signal"].(float64)
					host, _ := st["hostname"].(string)
					cip, _ := st["ip"].(string)
					lm.Clients = append(lm.Clients, LiveClient{
						MAC:        strings.ToLower(fmt.Sprint(st["mac"])),
						IP:         cip,
						Hostname:   host,
						ESSID:      essid,
						Band:       band,
						Channel:    ch,
						Proto:      proto,
						Signal:     int(sig),
						TxRateMbps: math.Round(txRate/100.0) / 10.0,
						RxRateMbps: math.Round(rxRate/100.0) / 10.0,
						TxBytes:    int64(txBytes),
						RxBytes:    int64(rxBytes),
						Uptime:     int64(cUptime),
					})
				}
			}
		}
	}
	lm.Channels = make([]string, 0, len(chSet))
	for c := range chSet {
		lm.Channels = append(lm.Channels, c)
	}
	sort.Strings(lm.Channels)
	return lm
}

func (s *Store) GetDevice(mac string) *Device {
	s.mu.RLock()
	defer s.mu.RUnlock()
	d, ok := s.state.Devices[strings.ToLower(mac)]
	if !ok {
		return nil
	}
	cp := *d
	return &cp
}

func (s *Store) ListDevices() []*Device {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Device, 0, len(s.state.Devices))
	for _, d := range s.state.Devices {
		cp := *d
		out = append(out, &cp)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].LastSeen > out[j].LastSeen })
	return out
}

func (s *Store) UpsertFromInform(mac string, payload map[string]any, authKeyHex string, useGCM, adopted bool) *Device {
	live := extractLiveMetrics(payload)

	s.mu.Lock()
	defer s.mu.Unlock()
	mac = strings.ToLower(mac)
	d, exists := s.state.Devices[mac]
	if !exists {
		d = &Device{
			MAC:           mac,
			AuthKey:       strings.ToLower(authKeyHex),
			LEDColor:      "#0069d6",
			LEDBrightness: 80,
			TxPower2G:     "auto",
			TxPower5G:     "auto",
		}
		s.state.Devices[mac] = d
	}
	changedMeta := !exists
	if v, _ := payload["model"].(string); v != "" && v != d.Model {
		d.Model = v
		changedMeta = true
	}
	if v, _ := payload["model_display"].(string); v != "" {
		d.ModelDisplay = v
	} else if d.ModelDisplay == "" {
		d.ModelDisplay = d.Model
	}
	if v, _ := payload["ip"].(string); v != "" && v != d.IP {
		d.IP = v
		changedMeta = true
	}
	if v, _ := payload["version"].(string); v != "" && v != d.Version {
		d.Version = v
		changedMeta = true
	}
	if v, _ := payload["cfgversion"].(string); v != "" {
		d.CfgVersion = v
	}
	if d.Name == "" {
		if h, _ := payload["hostname"].(string); h != "" {
			d.Name = h
		} else {
			d.Name = mac
		}
	}
	d.UseAESGCM = useGCM
	d.Adopted = adopted
	d.LastSeen = time.Now().Unix()
	d.Live = live

	if changedMeta {
		_ = s.saveLocked()
	}
	cp := *d
	return &cp
}

func (s *Store) RegisterDevice(mac, authKeyHex, name, ip string, useGCM bool) *Device {
	s.mu.Lock()
	defer s.mu.Unlock()
	mac = strings.ToLower(strings.TrimSpace(mac))
	d, ok := s.state.Devices[mac]
	if !ok {
		d = &Device{MAC: mac, LEDColor: "#0069d6", LEDBrightness: 80, TxPower2G: "auto", TxPower5G: "auto"}
		s.state.Devices[mac] = d
	}
	d.AuthKey = strings.ToLower(strings.TrimSpace(authKeyHex))
	d.UseAESGCM = useGCM
	d.Adopted = true
	if name != "" {
		d.Name = name
	} else if d.Name == "" {
		d.Name = mac
	}
	if ip != "" {
		d.IP = ip
	}
	_ = s.saveLocked()
	cp := *d
	return &cp
}

func (s *Store) UpdateDeviceConfig(mac string, fn func(*Device)) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, ok := s.state.Devices[strings.ToLower(mac)]
	if !ok {
		return false
	}
	fn(d)
	_ = s.saveLocked()
	return true
}

func (s *Store) EnqueueCommand(mac string, cmd map[string]any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := strings.ToLower(mac)
	s.commands[m] = append(s.commands[m], cmd)
}

func (s *Store) PopCommand(mac string) map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := strings.ToLower(mac)
	q := s.commands[m]
	if len(q) == 0 {
		return nil
	}
	cmd := q[0]
	if len(q) == 1 {
		delete(s.commands, m)
	} else {
		s.commands[m] = q[1:]
	}
	return cmd
}

func (s *Store) ListWLANs() []WLAN {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]WLAN, len(s.state.WLANs))
	copy(out, s.state.WLANs)
	return out
}

func (s *Store) SaveWLAN(w WLAN) WLAN {
	s.mu.Lock()
	defer s.mu.Unlock()
	if w.ID > 0 {
		for i := range s.state.WLANs {
			if s.state.WLANs[i].ID == w.ID {
				s.state.WLANs[i] = w
				_ = s.saveLocked()
				return w
			}
		}
	}
	w.ID = s.state.NextWLANID
	s.state.NextWLANID++
	s.state.WLANs = append(s.state.WLANs, w)
	_ = s.saveLocked()
	return w
}

func (s *Store) DeleteWLAN(id int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := s.state.WLANs[:0]
	for _, w := range s.state.WLANs {
		if w.ID != id {
			out = append(out, w)
		}
	}
	s.state.WLANs = out
	_ = s.saveLocked()
}

func (s *Store) GetAliases() map[string]ClientAlias {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string]ClientAlias, len(s.state.ClientAliases))
	for k, v := range s.state.ClientAliases {
		out[k] = v
	}
	return out
}

func (s *Store) SetAlias(mac, alias, note string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := strings.ToLower(mac)
	if alias == "" && note == "" {
		delete(s.state.ClientAliases, m)
	} else {
		s.state.ClientAliases[m] = ClientAlias{Alias: alias, Note: note}
	}
	_ = s.saveLocked()
}

func (s *Store) GetSettings() Settings {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state.Settings
}

func (s *Store) UpdateSettings(fn func(*Settings)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fn(&s.state.Settings)
	_ = s.saveLocked()
}

func (s *Store) ReplaceWLANs(wlans []WLAN) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.WLANs = make([]WLAN, len(wlans))
	copy(s.state.WLANs, wlans)
	maxID := 0
	for _, w := range wlans {
		if w.ID > maxID {
			maxID = w.ID
		}
	}
	s.state.NextWLANID = maxID + 1
	_ = s.saveLocked()
}
