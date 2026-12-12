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

	"simpleubiquiti/internal/catalog"
	"simpleubiquiti/internal/protocol"
)

const (
	AdoptionUnadopted = "unadopted"
	AdoptionPending   = "pending"
	AdoptionAdopted   = "adopted"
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

type LivePort struct {
	PortIdx    int     `json:"port_idx"`
	Name       string  `json:"name"`
	Up         bool    `json:"up"`
	Speed      int     `json:"speed"`
	FullDuplex bool    `json:"full_duplex"`
	IsUplink   bool    `json:"is_uplink"`
	PoEEnable  bool    `json:"poe_enable"`
	PoEPower   float64 `json:"poe_power"`
	TxBytes    int64   `json:"tx_bytes"`
	RxBytes    int64   `json:"rx_bytes"`
}

type LiveMetrics struct {
	CPU      string       `json:"cpu"`
	Mem      string       `json:"mem"`
	Uptime   int64        `json:"uptime"`
	Locating bool         `json:"locating"`
	Channels []string     `json:"channels"`
	Clients  []LiveClient `json:"clients"`
	Ports    []LivePort   `json:"ports,omitempty"`
}

type Device struct {
	MAC                  string       `json:"mac"`
	Name                 string       `json:"name"`
	Model                string       `json:"model,omitempty"`
	ModelDisplay         string       `json:"model_display,omitempty"`
	SysID                uint32       `json:"sysid,omitempty"`
	Family               string       `json:"family,omitempty"`
	Chipset              string       `json:"chipset,omitempty"`
	IdentityConflict     bool         `json:"-"`
	IdentityNote         string       `json:"-"`
	InformMinInterval    int          `json:"-"`
	IP                   string       `json:"ip,omitempty"`
	Version              string       `json:"version,omitempty"`
	AuthKey              string       `json:"auth_key,omitempty"`
	PendingAuthKey       string       `json:"pending_auth_key,omitempty"`
	AdoptionState        string       `json:"adoption_state"`
	UseAESGCM            bool         `json:"use_aes_gcm"`
	Adopted              bool         `json:"adopted"`
	FromUCI              bool         `json:"-"`
	CfgVersion           string       `json:"-"`
	DesiredCfgVersion    string       `json:"desired_cfgversion,omitempty"`
	LEDEnabled           bool         `json:"led_enabled"`
	LEDColor             string       `json:"led_color"`
	LEDBrightness        int          `json:"led_brightness"`
	Channel2G            int          `json:"channel_2g"`
	Channel5G            int          `json:"channel_5g"`
	TxPower2G            string       `json:"txpower_2g"`
	TxPower5G            string       `json:"txpower_5g"`
	LastSeen             int64        `json:"-"`
	LastProvisionAttempt int64        `json:"-"`
	Live                 *LiveMetrics `json:"-"`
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
	BindInterface  string `json:"bind_interface"`
	AdvertiseIP    string `json:"advertise_ip"`
}

type UCIDevice struct {
	MAC           string
	Name          string
	AuthKey       string
	HasLEDEnabled bool
	LEDEnabled    bool
	LEDColor      string
	HasBrightness bool
	LEDBrightness int
	HasChannel2G  bool
	Channel2G     int
	HasChannel5G  bool
	Channel5G     int
}

type UCISnapshot struct {
	Settings Settings
	Devices  []UCIDevice
	WLANs    []WLAN
}

// durableState is persisted under /etc/simpleubiquiti/state.json (mode 0600).
// It stores only durable records (device keys, adoption state, desired config,
// client aliases) and is never written on routine Inform heartbeats.
type durableState struct {
	Devices       map[string]*Device     `json:"devices"`
	ClientAliases map[string]ClientAlias `json:"client_aliases"`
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
	path     string // durable path under /etc/simpleubiquiti/state.json (or "" for in-memory tests)
	state    State
	commands map[string][]map[string]any
}

func DefaultSettings() Settings {
	return Settings{
		CountryCode:    "156",
		Timezone:       "CST-8",
		SSHUsername:    "ubnt",
		InformInterval: 15,
	}
}

func NormalizeMAC(mac string) string {
	return strings.ToLower(strings.TrimSpace(mac))
}

func Open(durablePath string) (*Store, error) {
	s := &Store{
		path:     durablePath,
		commands: make(map[string][]map[string]any),
	}
	if durablePath != "" {
		data, err := os.ReadFile(durablePath)
		if err == nil {
			var ds durableState
			if uerr := json.Unmarshal(data, &ds); uerr != nil {
				return nil, fmt.Errorf("parse durable state %s: %w", durablePath, uerr)
			}
			s.state.Devices = ds.Devices
			s.state.ClientAliases = ds.ClientAliases
		} else if !os.IsNotExist(err) {
			return nil, fmt.Errorf("read durable state %s: %w", durablePath, err)
		}
	}
	s.ensureDefaults()
	for mac, d := range s.state.Devices {
		if d == nil {
			delete(s.state.Devices, mac)
			continue
		}
		d.MAC = NormalizeMAC(d.MAC)
		if d.MAC == "" {
			d.MAC = NormalizeMAC(mac)
		}
		normalizeDeviceState(d)
	}
	return s, nil
}

func normalizeDeviceState(d *Device) {
	if d.LEDColor == "" {
		d.LEDColor = "#0069d6"
	}
	if d.LEDBrightness < 0 || d.LEDBrightness > 100 {
		d.LEDBrightness = 80
	}
	if d.TxPower2G == "" {
		d.TxPower2G = "auto"
	}
	if d.TxPower5G == "" {
		d.TxPower5G = "auto"
	}
	d.AuthKey = strings.ToLower(strings.TrimSpace(d.AuthKey))
	d.PendingAuthKey = strings.ToLower(strings.TrimSpace(d.PendingAuthKey))
	switch d.AdoptionState {
	case AdoptionAdopted:
		if len(d.AuthKey) == 32 {
			d.Adopted = true
		} else {
			d.AdoptionState = AdoptionUnadopted
			d.Adopted = false
		}
	case AdoptionPending:
		d.Adopted = false
		if len(d.PendingAuthKey) != 32 {
			d.AdoptionState = AdoptionUnadopted
		}
	case AdoptionUnadopted:
		d.Adopted = false
	default:
		if d.Adopted && len(d.AuthKey) == 32 {
			d.AdoptionState = AdoptionAdopted
		} else if len(d.PendingAuthKey) == 32 {
			d.AdoptionState = AdoptionPending
			d.Adopted = false
		} else {
			d.AdoptionState = AdoptionUnadopted
			d.Adopted = false
		}
	}
}

func (s *Store) ensureDefaults() {
	if s.state.Devices == nil {
		s.state.Devices = make(map[string]*Device)
	}
	if s.state.ClientAliases == nil {
		s.state.ClientAliases = make(map[string]ClientAlias)
	}
	def := DefaultSettings()
	if s.state.Settings.CountryCode == "" {
		s.state.Settings.CountryCode = def.CountryCode
	}
	if s.state.Settings.Timezone == "" {
		s.state.Settings.Timezone = def.Timezone
	}
	if s.state.Settings.SSHUsername == "" {
		s.state.Settings.SSHUsername = def.SSHUsername
	}
	if s.state.Settings.InformInterval <= 0 {
		s.state.Settings.InformInterval = def.InformInterval
	}
	if s.state.NextWLANID <= 0 {
		s.state.NextWLANID = 1
	}
}

func (s *Store) saveDurableLocked() error {
	if s.path == "" {
		return nil
	}
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	_ = os.Chmod(dir, 0o700)

	durableDevices := make(map[string]*Device)
	for mac, d := range s.state.Devices {
		if d == nil {
			continue
		}
		// Persist only devices that are adopted, pending adoption, or came from UCI.
		if d.AdoptionState == AdoptionUnadopted && !d.FromUCI && len(d.AuthKey) != 32 && len(d.PendingAuthKey) != 32 {
			continue
		}
		cp := *d
		cp.Live = nil
		durableDevices[mac] = &cp
	}

	ds := durableState{
		Devices:       durableDevices,
		ClientAliases: s.state.ClientAliases,
	}
	raw, err := json.MarshalIndent(&ds, "", "  ")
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

	// Read-only switch port_table observation.
	if pts, ok := payload["port_table"].([]any); ok {
		for _, pi := range pts {
			p, ok := pi.(map[string]any)
			if !ok {
				continue
			}
			idxF, _ := p["port_idx"].(float64)
			speedF, _ := p["speed"].(float64)
			txF, _ := p["tx_bytes"].(float64)
			rxF, _ := p["rx_bytes"].(float64)
			poePowF, _ := p["poe_power"].(float64)
			if poePowF == 0 {
				if ps, ok := p["poe_power"].(string); ok {
					_, _ = fmt.Sscanf(ps, "%f", &poePowF)
				}
			}
			name, _ := p["name"].(string)
			up, _ := p["up"].(bool)
			fdx, _ := p["full_duplex"].(bool)
			uplink, _ := p["is_uplink"].(bool)
			poeEn, _ := p["poe_enable"].(bool)
			lm.Ports = append(lm.Ports, LivePort{
				PortIdx:    int(idxF),
				Name:       name,
				Up:         up,
				Speed:      int(speedF),
				FullDuplex: fdx,
				IsUplink:   uplink,
				PoEEnable:  poeEn,
				PoEPower:   poePowF,
				TxBytes:    int64(txF),
				RxBytes:    int64(rxF),
			})
		}
		sort.Slice(lm.Ports, func(i, j int) bool { return lm.Ports[i].PortIdx < lm.Ports[j].PortIdx })
	}

	return lm
}

func (s *Store) GetDevice(mac string) *Device {
	s.mu.RLock()
	defer s.mu.RUnlock()
	d, ok := s.state.Devices[NormalizeMAC(mac)]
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
	sort.Slice(out, func(i, j int) bool {
		if out[i].LastSeen != out[j].LastSeen {
			return out[i].LastSeen > out[j].LastSeen
		}
		return out[i].MAC < out[j].MAC
	})
	return out
}

func (s *Store) UpsertFromInform(mac string, payload map[string]any, keyKind protocol.KeyKind, useGCM bool) (*Device, bool) {
	isPartial, _ := payload["inform_as_notif"].(bool)
	if !isPartial {
		isPartial, _ = payload["inform_as_request"].(bool)
	}
	var live *LiveMetrics
	if !isPartial {
		live = extractLiveMetrics(payload)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	mac = NormalizeMAC(mac)
	d, exists := s.state.Devices[mac]
	if !exists {
		d = &Device{
			MAC:           mac,
			AdoptionState: AdoptionUnadopted,
			Adopted:       false,
			LEDColor:      "#0069d6",
			LEDBrightness: 80,
			TxPower2G:     "auto",
			TxPower5G:     "auto",
		}
		s.state.Devices[mac] = d
	}

	durableChanged := false
	newlyConfirmed := false

	if v, _ := payload["model"].(string); v != "" {
		d.Model = v
	}
	if sid := catalog.ParseSysID(payload["sysid"]); sid != 0 {
		d.SysID = sid
	}
	if idRes := catalog.Identify(d.Model, d.SysID); idRes.Conflict {
		d.IdentityConflict = true
		d.IdentityNote = idRes.Reason
	} else {
		d.IdentityConflict = false
		d.IdentityNote = ""
		if idRes.Profile != nil {
			d.Family = idRes.Profile.Family
			d.Chipset = idRes.Profile.Chipset
			if d.Model == "" {
				d.Model = idRes.Profile.Model
			}
		}
	}
	if v, _ := payload["model_display"].(string); v != "" {
		d.ModelDisplay = v
	} else if d.ModelDisplay == "" {
		if idRes := catalog.Identify(d.Model, d.SysID); idRes.Profile != nil && idRes.Profile.SKU != "" {
			d.ModelDisplay = idRes.Profile.SKU
		} else {
			d.ModelDisplay = d.Model
		}
	}
	if v, _ := payload["ip"].(string); v != "" {
		d.IP = v
	}
	if v, _ := payload["version"].(string); v != "" {
		d.Version = v
	}
	if v, _ := payload["cfgversion"].(string); v != "" {
		d.CfgVersion = v
	}
	if minInt, ok := payload["inform_min_interval"].(float64); ok && minInt > 0 {
		d.InformMinInterval = int(minInt)
	}
	if d.Name == "" {
		if h, _ := payload["hostname"].(string); h != "" {
			d.Name = h
		} else {
			d.Name = mac
		}
	}
	if d.UseAESGCM != useGCM {
		d.UseAESGCM = useGCM
		if d.AdoptionState != AdoptionUnadopted {
			durableChanged = true
		}
	}

	switch keyKind {
	case protocol.KeyKindPending:
		if len(d.PendingAuthKey) == 32 {
			d.AuthKey = d.PendingAuthKey
			d.PendingAuthKey = ""
			d.AdoptionState = AdoptionAdopted
			d.Adopted = true
			d.LastProvisionAttempt = 0
			durableChanged = true
			newlyConfirmed = true
		}
	case protocol.KeyKindConfirmed:
		if d.AdoptionState != AdoptionAdopted || !d.Adopted || d.PendingAuthKey != "" {
			d.AdoptionState = AdoptionAdopted
			d.Adopted = true
			d.PendingAuthKey = ""
			durableChanged = true
		}
	case protocol.KeyKindDefault:
		// Never clear pending adoption state or confirmed keys on default-key Inform.
		if d.AdoptionState == "" {
			d.AdoptionState = AdoptionUnadopted
			d.Adopted = false
		}
	}

	d.LastSeen = time.Now().Unix()
	if live != nil {
		d.Live = live
	}

	if durableChanged {
		_ = s.saveDurableLocked()
	}
	cp := *d
	return &cp, newlyConfirmed
}

// StartAdoption persists a pending adoption key before delivering setparam to the AP.
func (s *Store) StartAdoption(mac, newKeyHex, desiredCfgVer string) (*Device, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := NormalizeMAC(mac)
	d, ok := s.state.Devices[m]
	if !ok {
		return nil, fmt.Errorf("device not found")
	}
	prevPending := d.PendingAuthKey
	prevState := d.AdoptionState
	prevAdopted := d.Adopted
	prevDesired := d.DesiredCfgVersion

	d.PendingAuthKey = strings.ToLower(strings.TrimSpace(newKeyHex))
	d.AdoptionState = AdoptionPending
	d.Adopted = false
	d.DesiredCfgVersion = desiredCfgVer
	d.LastProvisionAttempt = 0

	if err := s.saveDurableLocked(); err != nil {
		d.PendingAuthKey = prevPending
		d.AdoptionState = prevState
		d.Adopted = prevAdopted
		d.DesiredCfgVersion = prevDesired
		return nil, fmt.Errorf("persist pending adoption key: %w", err)
	}
	cp := *d
	return &cp, nil
}

func (s *Store) RegisterDevice(mac, authKeyHex, name, ip string, useGCM bool) (*Device, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := NormalizeMAC(mac)
	d, ok := s.state.Devices[m]
	if !ok {
		d = &Device{
			MAC:           m,
			LEDColor:      "#0069d6",
			LEDBrightness: 80,
			TxPower2G:     "auto",
			TxPower5G:     "auto",
		}
		s.state.Devices[m] = d
	}
	d.AuthKey = strings.ToLower(strings.TrimSpace(authKeyHex))
	d.PendingAuthKey = ""
	d.UseAESGCM = useGCM
	d.AdoptionState = AdoptionAdopted
	d.Adopted = true
	if name != "" {
		d.Name = name
	} else if d.Name == "" {
		d.Name = m
	}
	if ip != "" {
		d.IP = ip
	}
	if err := s.saveDurableLocked(); err != nil {
		return nil, err
	}
	cp := *d
	return &cp, nil
}

func (s *Store) UpdateDeviceConfig(mac string, fn func(*Device)) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, ok := s.state.Devices[NormalizeMAC(mac)]
	if !ok {
		return false, nil
	}
	fn(d)
	normalizeDeviceState(d)
	if err := s.saveDurableLocked(); err != nil {
		return true, err
	}
	return true, nil
}

func (s *Store) MarkProvisionAttempt(mac string, ts int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if d, ok := s.state.Devices[NormalizeMAC(mac)]; ok {
		d.LastProvisionAttempt = ts
	}
}

func (s *Store) EnqueueCommand(mac string, cmd map[string]any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := NormalizeMAC(mac)
	s.commands[m] = append(s.commands[m], cmd)
}

func (s *Store) PeekCommand(mac string) map[string]any {
	s.mu.RLock()
	defer s.mu.RUnlock()
	q := s.commands[NormalizeMAC(mac)]
	if len(q) == 0 {
		return nil
	}
	return q[0]
}

func (s *Store) DropCommand(mac string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := NormalizeMAC(mac)
	q := s.commands[m]
	if len(q) <= 1 {
		delete(s.commands, m)
	} else {
		s.commands[m] = q[1:]
	}
}

func (s *Store) PopCommand(mac string) map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := NormalizeMAC(mac)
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
				return w
			}
		}
	}
	w.ID = s.state.NextWLANID
	s.state.NextWLANID++
	s.state.WLANs = append(s.state.WLANs, w)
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

func (s *Store) SetAlias(mac, alias, note string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := NormalizeMAC(mac)
	if alias == "" && note == "" {
		delete(s.state.ClientAliases, m)
	} else {
		s.state.ClientAliases[m] = ClientAlias{Alias: alias, Note: note}
	}
	return s.saveDurableLocked()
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
}

// ApplyUCISnapshot atomically replaces settings, WLANs (including 0 WLANs),
// and reconciles UCI-managed devices while preserving live telemetry and
// durable adoption keys.
func (s *Store) ApplyUCISnapshot(snap UCISnapshot) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.state.Settings = snap.Settings
	s.state.WLANs = make([]WLAN, len(snap.WLANs))
	copy(s.state.WLANs, snap.WLANs)
	maxID := 0
	for _, w := range snap.WLANs {
		if w.ID > maxID {
			maxID = w.ID
		}
	}
	s.state.NextWLANID = maxID + 1

	seenUCI := make(map[string]bool, len(snap.Devices))
	durableChanged := false

	for _, ud := range snap.Devices {
		m := NormalizeMAC(ud.MAC)
		if m == "" {
			continue
		}
		seenUCI[m] = true
		d, exists := s.state.Devices[m]
		if !exists {
			d = &Device{
				MAC:           m,
				AdoptionState: AdoptionUnadopted,
				UseAESGCM:     true,
				LEDColor:      "#0069d6",
				LEDBrightness: 80,
				TxPower2G:     "auto",
				TxPower5G:     "auto",
			}
			s.state.Devices[m] = d
			durableChanged = true
		}
		d.FromUCI = true
		if ud.Name != "" && d.Name != ud.Name {
			d.Name = ud.Name
			durableChanged = true
		} else if d.Name == "" {
			d.Name = m
		}
		if len(ud.AuthKey) == 32 && d.AuthKey != ud.AuthKey {
			d.AuthKey = ud.AuthKey
			d.PendingAuthKey = ""
			d.AdoptionState = AdoptionAdopted
			d.Adopted = true
			durableChanged = true
		} else if len(d.AuthKey) == 32 && d.AdoptionState != AdoptionPending {
			d.AdoptionState = AdoptionAdopted
			d.Adopted = true
		}

		newLEDEnabled := false
		if ud.HasLEDEnabled {
			newLEDEnabled = ud.LEDEnabled
		}
		if d.LEDEnabled != newLEDEnabled {
			d.LEDEnabled = newLEDEnabled
			durableChanged = true
		}

		newLEDColor := "#0069d6"
		if ud.LEDColor != "" {
			newLEDColor = ud.LEDColor
		}
		if d.LEDColor != newLEDColor {
			d.LEDColor = newLEDColor
			durableChanged = true
		}

		newBright := 80
		if ud.HasBrightness {
			newBright = ud.LEDBrightness
		}
		if d.LEDBrightness != newBright {
			d.LEDBrightness = newBright
			durableChanged = true
		}

		newCh2 := 0
		if ud.HasChannel2G {
			newCh2 = ud.Channel2G
		}
		if d.Channel2G != newCh2 {
			d.Channel2G = newCh2
			durableChanged = true
		}

		newCh5 := 0
		if ud.HasChannel5G {
			newCh5 = ud.Channel5G
		}
		if d.Channel5G != newCh5 {
			d.Channel5G = newCh5
			durableChanged = true
		}
		normalizeDeviceState(d)
	}

	// Reconcile devices removed from UCI.
	for m, d := range s.state.Devices {
		if d.FromUCI && !seenUCI[m] {
			delete(s.state.Devices, m)
			delete(s.commands, m)
			durableChanged = true
		}
	}

	if durableChanged {
		return s.saveDurableLocked()
	}
	return nil
}
