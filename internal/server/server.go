package server

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"simpleubiquiti/internal/catalog"
	"simpleubiquiti/internal/cfg"
	"simpleubiquiti/internal/discovery"
	"simpleubiquiti/internal/firmware"
	"simpleubiquiti/internal/protocol"
	"simpleubiquiti/internal/store"
	"simpleubiquiti/internal/uci"
)

const provisionRetryBackoffSec = 10

type Server struct {
	Store       *store.Store
	Discovery   *discovery.Listener
	FirmwareDir string
	UCIPath     string
	InformPort  int
}

func DetectInterfaceIP(ifname string) string {
	if strings.TrimSpace(ifname) == "" {
		return ""
	}
	iface, err := net.InterfaceByName(strings.TrimSpace(ifname))
	if err != nil || iface.Flags&net.FlagUp == 0 {
		return ""
	}
	addrs, err := iface.Addrs()
	if err != nil {
		return ""
	}
	for _, a := range addrs {
		if ipNet, ok := a.(*net.IPNet); ok && ipNet.IP.To4() != nil {
			return ipNet.IP.String()
		}
	}
	return ""
}

func DetectLANIP() string {
	if ip := DetectInterfaceIP("br-lan"); ip != "" {
		return ip
	}
	conn, err := net.Dial("udp", "10.255.255.255:1")
	if err == nil {
		defer conn.Close()
		if addr, ok := conn.LocalAddr().(*net.UDPAddr); ok {
			return addr.IP.String()
		}
	}
	ifaces, err := net.Interfaces()
	if err == nil {
		for _, iface := range ifaces {
			if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
				continue
			}
			addrs, _ := iface.Addrs()
			for _, a := range addrs {
				if ipNet, ok := a.(*net.IPNet); ok && ipNet.IP.To4() != nil {
					return ipNet.IP.String()
				}
			}
		}
	}
	return "127.0.0.1"
}

func (s *Server) ResolveAdvertisedIP() string {
	settings := s.Store.GetSettings()
	if ip := strings.TrimSpace(settings.AdvertiseIP); ip != "" {
		return ip
	}
	if ip := DetectInterfaceIP(settings.BindInterface); ip != "" {
		return ip
	}
	return DetectLANIP()
}

func (s *Server) informURL() (string, string) {
	ip := s.ResolveAdvertisedIP()
	return ip, fmt.Sprintf("http://%s:%d/inform", ip, s.InformPort)
}

// InformHandler serves ONLY /inform and /firmware/* on LAN.
func (s *Server) InformHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/inform", s.handleInform)
	mux.HandleFunc("/firmware/", s.handleServeFirmware)
	return mux
}

func (s *Server) handleInform(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, protocol.MaxDecodedBytes))
	if err != nil || len(raw) < protocol.HeaderSize {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	h, err := protocol.ParseHeader(raw)
	if err != nil {
		http.Error(w, "bad header", http.StatusBadRequest)
		return
	}

	dev := s.Store.GetDevice(h.MAC)
	var confirmedKey, pendingKey []byte
	if dev != nil {
		if len(dev.AuthKey) == 32 {
			confirmedKey, _ = hex.DecodeString(dev.AuthKey)
		}
		if len(dev.PendingAuthKey) == 32 {
			pendingKey, _ = hex.DecodeString(dev.PendingAuthKey)
		}
	}

	pkt, err := protocol.DecodeWithKeys(raw, confirmedKey, pendingKey)
	if err != nil {
		http.Error(w, "decrypt failed", http.StatusBadRequest)
		return
	}

	useGCM := h.Flags&protocol.FlagAESGCM != 0
	activeKey := protocol.DefaultAuthKey[:]
	switch pkt.KeyKind {
	case protocol.KeyKindPending:
		if len(pendingKey) == 16 {
			activeKey = pendingKey
		}
	case protocol.KeyKindConfirmed:
		if len(confirmedKey) == 16 {
			activeKey = confirmedKey
		}
	}

	updatedDev, newlyConfirmed := s.Store.UpsertFromInform(pkt.Header.MAC, pkt.Payload, pkt.KeyKind, useGCM)
	if newlyConfirmed && s.UCIPath != "" {
		if uerr := uci.UpsertDeviceInUCI(s.UCIPath, store.UCIDevice{
			MAC:           updatedDev.MAC,
			Name:          updatedDev.Name,
			AuthKey:       updatedDev.AuthKey,
			HasLEDEnabled: true,
			LEDEnabled:    updatedDev.LEDEnabled,
			LEDColor:      updatedDev.LEDColor,
			HasBrightness: true,
			LEDBrightness: updatedDev.LEDBrightness,
			HasChannel2G:  true,
			Channel2G:     updatedDev.Channel2G,
			HasChannel5G:  true,
			Channel5G:     updatedDev.Channel5G,
		}); uerr != nil {
			log.Printf("persist confirmed device %s to UCI failed: %v", updatedDev.MAC, uerr)
		}
	}

	settings := s.Store.GetSettings()
	_, infURL := s.informURL()
	now := time.Now().Unix()

	isNotif, _ := pkt.Payload["inform_as_notif"].(bool)
	isReq, _ := pkt.Payload["inform_as_request"].(bool)

	var respPayload map[string]any
	dropOneOff := false
	markProvision := false

	switch {
	case isNotif || isReq:
		// Notification/request Informs get an idle reply without disrupting normal state transitions.

	case updatedDev.AdoptionState == store.AdoptionPending && len(updatedDev.PendingAuthKey) == 32 && pkt.KeyKind == protocol.KeyKindDefault:
		// Phase 1 (management-only handoff): send ONLY mgmt_cfg with the new authkey.
		// Never transmit site WLAN secrets under the factory default key.
		if updatedDev.LastProvisionAttempt == 0 || now-updatedDev.LastProvisionAttempt >= provisionRetryBackoffSec {
			bootstrapVer := "0000000000000001"
			mgmtCfg := cfg.BuildMgmtCfg(updatedDev.PendingAuthKey, bootstrapVer, infURL, updatedDev.LEDEnabled, useGCM)
			respPayload = map[string]any{
				"_type":      "setparam",
				"mgmt_cfg":   mgmtCfg,
				"cfgversion": bootstrapVer,
			}
			markProvision = true
		}

	case updatedDev.AdoptionState == store.AdoptionAdopted && pkt.KeyKind != protocol.KeyKindDefault:
		// Phase 2 / steady state: confirmed device using its expected key.
		if cmd := s.Store.PeekCommand(pkt.Header.MAC); cmd != nil {
			respPayload = cmd
			dropOneOff = true
		} else if updatedDev.DesiredCfgVersion != "" && updatedDev.DesiredCfgVersion != updatedDev.CfgVersion {
			if updatedDev.LastProvisionAttempt == 0 || now-updatedDev.LastProvisionAttempt >= provisionRetryBackoffSec {
				sysCfg, cfgver, berr := cfg.BuildSystemCfg(updatedDev, s.Store.ListWLANs(), settings)
				if berr != nil {
					log.Printf("build desired cfg for %s failed: %v", updatedDev.MAC, berr)
				} else {
					if cfgver != updatedDev.DesiredCfgVersion {
						_, _ = s.Store.UpdateDeviceConfig(updatedDev.MAC, func(d *store.Device) {
							d.DesiredCfgVersion = cfgver
						})
					}
					mgmtCfg := cfg.BuildMgmtCfg("", cfgver, infURL, updatedDev.LEDEnabled, useGCM)
					respPayload = map[string]any{
						"_type":      "setparam",
						"mgmt_cfg":   mgmtCfg,
						"system_cfg": sysCfg,
						"cfgversion": cfgver,
					}
					markProvision = true
				}
			}
		}
	}

	if respPayload == nil {
		interval := settings.InformInterval
		if updatedDev.InformMinInterval > interval {
			interval = updatedDev.InformMinInterval
		}
		respPayload = map[string]any{
			"_type":    "noop",
			"interval": interval,
		}
	}
	respPayload["server_time_in_utc"] = strconv.FormatInt(time.Now().UnixMilli(), 10)

	encoded, err := protocol.EncodeWithVersion(pkt.Header.MAC, pkt.Header.PacketVersion, respPayload, activeKey, useGCM, false)
	if err != nil {
		http.Error(w, "encode failed", http.StatusInternalServerError)
		return
	}
	if dropOneOff {
		s.Store.DropCommand(pkt.Header.MAC)
	}
	if markProvision {
		s.Store.MarkProvisionAttempt(pkt.Header.MAC, now)
	}
	w.Header().Set("Content-Type", "application/x-binary")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(encoded)
}

func (s *Server) handleServeFirmware(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/firmware/")
	if name == "" || !strings.HasSuffix(name, ".bin") || strings.Contains(name, "/") || strings.Contains(name, "\\") || strings.Contains(name, "..") {
		http.Error(w, "invalid filename", http.StatusBadRequest)
		return
	}
	p := filepath.Join(s.FirmwareDir, name)
	if _, err := os.Stat(p); err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	http.ServeFile(w, r, p)
}

// LocalAPIHandler binds ONLY to 127.0.0.1 for OpenWrt rpcd/LuCI calls.
func (s *Server) LocalAPIHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/rpc/", s.handleRPC)
	return mux
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) handleRPC(w http.ResponseWriter, r *http.Request) {
	method := strings.TrimPrefix(r.URL.Path, "/rpc/")
	var params map[string]any
	if r.Body != nil {
		_ = json.NewDecoder(io.LimitReader(r.Body, 2*1024*1024)).Decode(&params)
	}
	if params == nil {
		params = map[string]any{}
	}

	res, err := s.dispatchRPC(method, params)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func strParam(m map[string]any, k string) string {
	if v, ok := m[k].(string); ok {
		return strings.TrimSpace(v)
	}
	return ""
}

func intParam(m map[string]any, k string) int {
	if v, ok := m[k].(float64); ok {
		return int(v)
	}
	return 0
}

func boolParam(m map[string]any, k string) bool {
	if v, ok := m[k].(bool); ok {
		return v
	}
	return false
}

func (s *Server) dispatchRPC(method string, params map[string]any) (any, error) {
	lanIP, informURL := s.informURL()

	switch method {
	case "overview":
		return s.buildOverview(lanIP, informURL), nil

	case "register_device":
		macBytes, err := protocol.ParseMAC(strParam(params, "mac"))
		if err != nil {
			return nil, err
		}
		mac := protocol.FormatMAC(macBytes)
		key := strings.ToLower(strParam(params, "auth_key"))
		if len(key) != 32 {
			return nil, fmt.Errorf("auth_key must be 32 hex chars")
		}
		if _, err := hex.DecodeString(key); err != nil {
			return nil, fmt.Errorf("invalid hex auth_key")
		}
		dev, err := s.Store.RegisterDevice(mac, key, strParam(params, "name"), strParam(params, "ip"), true)
		if err != nil {
			return nil, fmt.Errorf("persist registered device failed: %w", err)
		}
		if s.UCIPath != "" {
			if uerr := uci.UpsertDeviceInUCI(s.UCIPath, store.UCIDevice{
				MAC:           dev.MAC,
				Name:          dev.Name,
				AuthKey:       dev.AuthKey,
				HasLEDEnabled: true,
				LEDEnabled:    dev.LEDEnabled,
				LEDColor:      dev.LEDColor,
				HasBrightness: true,
				LEDBrightness: dev.LEDBrightness,
				HasChannel2G:  true,
				Channel2G:     dev.Channel2G,
				HasChannel5G:  true,
				Channel5G:     dev.Channel5G,
			}); uerr != nil {
				return nil, fmt.Errorf("persist device to UCI failed: %w", uerr)
			}
		}
		return map[string]any{"ok": true, "mac": dev.MAC}, nil

	case "adopt_device":
		macBytes, err := protocol.ParseMAC(strParam(params, "mac"))
		if err != nil {
			return nil, err
		}
		mac := protocol.FormatMAC(macBytes)
		dev := s.Store.GetDevice(mac)
		if dev == nil {
			return nil, fmt.Errorf("device not found")
		}
		if dev.AdoptionState == store.AdoptionAdopted {
			return map[string]any{"ok": true, "adoption_state": dev.AdoptionState, "cfgversion": dev.DesiredCfgVersion}, nil
		}

		_, cfgver, err := cfg.BuildSystemCfg(dev, s.Store.ListWLANs(), s.Store.GetSettings())
		if err != nil {
			return nil, err
		}

		// Reuse existing pending key on repeated clicks to avoid racing mid-handoff.
		newKey := dev.PendingAuthKey
		if len(newKey) != 32 {
			var newKeyBytes [16]byte
			if _, err := io.ReadFull(rand.Reader, newKeyBytes[:]); err != nil {
				return nil, fmt.Errorf("generate auth key failed: %w", err)
			}
			newKey = hex.EncodeToString(newKeyBytes[:])
		}

		updated, err := s.Store.StartAdoption(mac, newKey, cfgver)
		if err != nil {
			return nil, err
		}
		if s.UCIPath != "" {
			if uerr := uci.UpsertDeviceInUCI(s.UCIPath, store.UCIDevice{
				MAC:           updated.MAC,
				Name:          updated.Name,
				HasLEDEnabled: true,
				LEDEnabled:    updated.LEDEnabled,
				LEDColor:      updated.LEDColor,
				HasBrightness: true,
				LEDBrightness: updated.LEDBrightness,
				HasChannel2G:  true,
				Channel2G:     updated.Channel2G,
				HasChannel5G:  true,
				Channel5G:     updated.Channel5G,
			}); uerr != nil {
				return nil, fmt.Errorf("persist device to UCI failed: %w", uerr)
			}
		}
		return map[string]any{"ok": true, "adoption_state": updated.AdoptionState, "cfgversion": cfgver}, nil

	case "provision_device":
		macBytes, err := protocol.ParseMAC(strParam(params, "mac"))
		if err != nil {
			return nil, err
		}
		mac := protocol.FormatMAC(macBytes)
		dev := s.Store.GetDevice(mac)
		if dev == nil {
			return nil, fmt.Errorf("device not found")
		}
		if dev.AdoptionState != store.AdoptionAdopted {
			return nil, fmt.Errorf("device %s is not adopted (state: %s)", mac, dev.AdoptionState)
		}

		candidate := *dev
		if _, has := params["channel_2g"]; has {
			candidate.Channel2G = intParam(params, "channel_2g")
		}
		if _, has := params["channel_5g"]; has {
			candidate.Channel5G = intParam(params, "channel_5g")
		}
		if _, has := params["led_enabled"]; has {
			candidate.LEDEnabled = boolParam(params, "led_enabled")
		}
		if _, has := params["led_color"]; has {
			if c := strParam(params, "led_color"); c != "" {
				candidate.LEDColor = c
			}
		}
		if _, has := params["led_brightness"]; has {
			b := intParam(params, "led_brightness")
			if b < 0 {
				b = 0
			} else if b > 100 {
				b = 100
			}
			candidate.LEDBrightness = b
		}

		_, cfgver, err := cfg.BuildSystemCfg(&candidate, s.Store.ListWLANs(), s.Store.GetSettings())
		if err != nil {
			return nil, err
		}

		ok, err := s.Store.UpdateDeviceConfig(mac, func(d *store.Device) {
			d.Channel2G = candidate.Channel2G
			d.Channel5G = candidate.Channel5G
			d.LEDEnabled = candidate.LEDEnabled
			d.LEDColor = candidate.LEDColor
			d.LEDBrightness = candidate.LEDBrightness
			d.DesiredCfgVersion = cfgver
			d.LastProvisionAttempt = 0
		})
		if !ok {
			return nil, fmt.Errorf("device not found")
		}
		if err != nil {
			return nil, fmt.Errorf("persist device config failed: %w", err)
		}
		return map[string]any{"ok": true, "cfgversion": cfgver}, nil

	case "preview_cfg":
		mac := strParam(params, "mac")
		dev := s.Store.GetDevice(mac)
		if dev == nil {
			return nil, fmt.Errorf("device not found")
		}
		sysCfg, cfgver, err := cfg.BuildSystemCfg(dev, s.Store.ListWLANs(), s.Store.GetSettings())
		if err != nil {
			return nil, err
		}
		return map[string]any{"ok": true, "cfgversion": cfgver, "system_cfg": cfg.RedactSystemCfg(sysCfg)}, nil

	case "device_command":
		mac := strParam(params, "mac")
		action := strParam(params, "action")
		dev := s.Store.GetDevice(mac)
		if dev == nil {
			return nil, fmt.Errorf("device not found")
		}
		if dev.AdoptionState != store.AdoptionAdopted {
			return nil, fmt.Errorf("device %s is not adopted (state: %s)", dev.MAC, dev.AdoptionState)
		}
		var cmd map[string]any
		switch action {
		case "reboot":
			cmd = map[string]any{"_type": "reboot", "reboot_type": "soft"}
		case "locate":
			cmd = map[string]any{"_type": "cmd", "cmd": "set-locate"}
		case "unlocate":
			cmd = map[string]any{"_type": "cmd", "cmd": "unset-locate"}
		case "kick-sta":
			sta := strings.ToLower(strParam(params, "sta_mac"))
			if sta == "" {
				return nil, fmt.Errorf("sta_mac required")
			}
			cmd = map[string]any{"_type": "cmd", "cmd": "kick-sta", "mac": sta}
		case "upgrade":
			if ok, reason := catalog.SupportsProvisioning(dev.Model, dev.SysID); !ok {
				return nil, fmt.Errorf("upgrade blocked: %s", reason)
			}
			fw := strParam(params, "firmware_file")
			if fw == "" || !strings.HasSuffix(fw, ".bin") || strings.Contains(fw, "/") || strings.Contains(fw, "..") {
				return nil, fmt.Errorf("invalid firmware_file")
			}
			if _, err := os.Stat(filepath.Join(s.FirmwareDir, fw)); err != nil {
				return nil, fmt.Errorf("local firmware file not found")
			}
			cmd = map[string]any{
				"_type": "upgrade",
				"url":   fmt.Sprintf("http://%s:%d/firmware/%s", lanIP, s.InformPort, fw),
			}
		default:
			return nil, fmt.Errorf("unsupported action: %s", action)
		}
		s.Store.EnqueueCommand(dev.MAC, cmd)
		return map[string]any{"ok": true}, nil

	case "save_wlan":
		return nil, fmt.Errorf("WLANs are managed via UCI (/etc/config/simpleubiquiti); use LuCI Save & Apply")

	case "delete_wlan":
		return nil, fmt.Errorf("WLANs are managed via UCI (/etc/config/simpleubiquiti); use LuCI Save & Apply")

	case "set_client_alias":
		mac := strParam(params, "mac")
		if mac == "" {
			return nil, fmt.Errorf("mac required")
		}
		if err := s.Store.SetAlias(mac, strParam(params, "alias"), strParam(params, "note")); err != nil {
			return nil, fmt.Errorf("persist alias failed: %w", err)
		}
		return map[string]any{"ok": true}, nil

	case "firmware_manual_check":
		results, err := firmware.ManualCheck(strParam(params, "model"))
		if err != nil {
			return nil, err
		}
		return map[string]any{"ok": true, "results": results}, nil

	case "firmware_manual_download":
		lf, sha, err := firmware.ManualDownload(s.FirmwareDir, strParam(params, "download_url"), strParam(params, "sha256"))
		if err != nil {
			return nil, err
		}
		return map[string]any{"ok": true, "file": lf, "sha256": sha}, nil

	default:
		return nil, fmt.Errorf("unknown method: %s", method)
	}
}

// AutoProvisionChanged updates DesiredCfgVersion for adopted devices whose
// rendered configuration differs from their reported or already-desired version.
// Delivery happens on Inform with backoff retry until acknowledged.
func (s *Server) AutoProvisionChanged() int {
	wlans := s.Store.ListWLANs()
	settings := s.Store.GetSettings()
	count := 0
	for _, d := range s.Store.ListDevices() {
		if d.AdoptionState != store.AdoptionAdopted || len(d.AuthKey) != 32 {
			continue
		}
		_, cfgver, err := cfg.BuildSystemCfg(d, wlans, settings)
		if err != nil {
			log.Printf("auto-provision skipped for %s: %v", d.MAC, err)
			continue
		}
		if cfgver == d.CfgVersion || cfgver == d.DesiredCfgVersion {
			continue
		}
		if _, err := s.Store.UpdateDeviceConfig(d.MAC, func(dev *store.Device) {
			dev.DesiredCfgVersion = cfgver
			dev.LastProvisionAttempt = 0
		}); err != nil {
			log.Printf("persist desired cfgversion for %s failed: %v", d.MAC, err)
			continue
		}
		count++
	}
	return count
}

func (s *Server) buildOverview(lanIP, informURL string) map[string]any {
	now := time.Now().Unix()
	devices := s.Store.ListDevices()
	aliases := s.Store.GetAliases()

	devViews := make([]map[string]any, 0, len(devices))
	knownMACs := make(map[string]bool, len(devices))
	clientViews := make([]map[string]any, 0)

	for _, d := range devices {
		knownMACs[strings.ToLower(d.MAC)] = true
		online := d.LastSeen > 0 && (now-d.LastSeen) <= 90
		var cpu, mem string
		var uptime int64
		var locating bool
		clientCount := 0
		channels := []string{}

		if d.Live != nil {
			cpu = d.Live.CPU
			mem = d.Live.Mem
			uptime = d.Live.Uptime
			locating = d.Live.Locating
			if len(d.Live.Channels) > 0 {
				channels = d.Live.Channels
			}
			if online {
				clientCount = len(d.Live.Clients)
				for _, c := range d.Live.Clients {
					al := aliases[c.MAC]
					clientViews = append(clientViews, map[string]any{
						"mac":          c.MAC,
						"ip":           c.IP,
						"hostname":     c.Hostname,
						"alias":        al.Alias,
						"ap_mac":       d.MAC,
						"ap_name":      d.Name,
						"essid":        c.ESSID,
						"band":         c.Band,
						"channel":      c.Channel,
						"proto":        c.Proto,
						"signal":       c.Signal,
						"tx_rate_mbps": c.TxRateMbps,
						"rx_rate_mbps": c.RxRateMbps,
						"tx_bytes":     c.TxBytes,
						"rx_bytes":     c.RxBytes,
						"uptime":       c.Uptime,
					})
				}
			}
		}
		configSynced := d.DesiredCfgVersion == "" || d.DesiredCfgVersion == d.CfgVersion
		provSupported, provReason := catalog.SupportsProvisioning(d.Model, d.SysID)
		var ports []store.LivePort
		if d.Live != nil && len(d.Live.Ports) > 0 {
			ports = d.Live.Ports
		}
		devViews = append(devViews, map[string]any{
			"mac":                 d.MAC,
			"name":                d.Name,
			"model":               d.Model,
			"model_display":       d.ModelDisplay,
			"sysid_hex":           catalog.FormatSysID(d.SysID),
			"family":              d.Family,
			"chipset":             d.Chipset,
			"identity_conflict":   d.IdentityConflict,
			"identity_note":       d.IdentityNote,
			"provision_supported": provSupported,
			"provision_note":      provReason,
			"ip":                  d.IP,
			"version":             d.Version,
			"adopted":             d.AdoptionState == store.AdoptionAdopted,
			"adoption_state":      d.AdoptionState,
			"online":              online,
			"discovered_only":     false,
			"last_seen":           d.LastSeen,
			"cfgversion":          d.CfgVersion,
			"desired_cfgversion":  d.DesiredCfgVersion,
			"config_synced":       configSynced,
			"led_enabled":         d.LEDEnabled,
			"led_color":           d.LEDColor,
			"led_brightness":      d.LEDBrightness,
			"channel_2g":          d.Channel2G,
			"channel_5g":          d.Channel5G,
			"cpu":                 cpu,
			"mem":                 mem,
			"uptime":              uptime,
			"client_count":        clientCount,
			"channels":            channels,
			"ports":               ports,
			"locating":            locating,
		})
	}

	if s.Discovery != nil {
		for _, dd := range s.Discovery.List() {
			if knownMACs[strings.ToLower(dd.MAC)] {
				continue
			}
			name := dd.Hostname
			if name == "" {
				name = dd.ModelDisplay
			}
			devViews = append(devViews, map[string]any{
				"mac":             dd.MAC,
				"name":            name,
				"model":           dd.Model,
				"model_display":   dd.ModelDisplay,
				"sysid_hex":       dd.SysIDHex,
				"family":          dd.Family,
				"chipset":         dd.Chipset,
				"ip":              dd.IP,
				"version":         dd.Version,
				"adopted":         false,
				"adoption_state":  store.AdoptionUnadopted,
				"online":          true,
				"discovered_only": true,
				"default":         dd.Default,
				"locating":        dd.Locating,
				"last_seen":       dd.LastSeen,
				"client_count":    0,
				"channels":        []string{},
			})
		}
	}

	sort.Slice(clientViews, func(i, j int) bool {
		ei, _ := clientViews[i]["essid"].(string)
		ej, _ := clientViews[j]["essid"].(string)
		if ei != ej {
			return ei < ej
		}
		si, _ := clientViews[i]["signal"].(int)
		sj, _ := clientViews[j]["signal"].(int)
		return si > sj
	})

	// Sanitized WLAN list without passphrases.
	rawWLANs := s.Store.ListWLANs()
	wlanViews := make([]map[string]any, 0, len(rawWLANs))
	for _, w := range rawWLANs {
		wlanViews = append(wlanViews, map[string]any{
			"id":      w.ID,
			"ssid":    w.SSID,
			"band":    w.Band,
			"enabled": w.Enabled,
			"hidden":  w.Hidden,
			"wpa3":    w.WPA3,
		})
	}

	return map[string]any{
		"ok":             true,
		"server_time":    now,
		"lan_ip":         lanIP,
		"inform_url":     informURL,
		"devices":        devViews,
		"clients":        clientViews,
		"wlans":          wlanViews,
		"local_firmware": firmware.ListLocal(s.FirmwareDir),
	}
}
