package server

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"simpleubiquiti/internal/cfg"
	"simpleubiquiti/internal/discovery"
	"simpleubiquiti/internal/firmware"
	"simpleubiquiti/internal/protocol"
	"simpleubiquiti/internal/store"
)

type Server struct {
	Store       *store.Store
	Discovery   *discovery.Listener
	FirmwareDir string
	InformPort  int
}

func DetectLANIP() string {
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
	raw, err := io.ReadAll(io.LimitReader(r.Body, 4*1024*1024))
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
	var knownKey []byte
	if dev != nil && len(dev.AuthKey) == 32 {
		knownKey, _ = hex.DecodeString(dev.AuthKey)
	}

	pkt, err := protocol.Decode(raw, knownKey)
	if err != nil {
		http.Error(w, "decrypt failed", http.StatusBadRequest)
		return
	}

	useGCM := h.Flags&protocol.FlagAESGCM != 0
	adopted := dev != nil && dev.Adopted && !pkt.UsedDefaultKey
	activeKey := protocol.DefaultAuthKey[:]
	if !pkt.UsedDefaultKey && len(knownKey) == 16 {
		activeKey = knownKey
	}

	s.Store.UpsertFromInform(pkt.Header.MAC, pkt.Payload, hex.EncodeToString(activeKey), useGCM, adopted)

	settings := s.Store.GetSettings()
	respPayload := s.Store.PopCommand(pkt.Header.MAC)
	if respPayload == nil {
		respPayload = map[string]any{
			"_type":    "noop",
			"interval": settings.InformInterval,
		}
	}

	encoded, err := protocol.Encode(pkt.Header.MAC, respPayload, activeKey, useGCM, false)
	if err != nil {
		http.Error(w, "encode failed", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/x-binary")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(encoded)
}

func (s *Server) handleServeFirmware(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/firmware/")
	if name == "" || strings.Contains(name, "/") || strings.Contains(name, "\\") || strings.Contains(name, "..") {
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
	lanIP := DetectLANIP()
	informURL := fmt.Sprintf("http://%s:%d/inform", lanIP, s.InformPort)

	switch method {
	case "overview":
		return s.buildOverview(lanIP, informURL), nil

	case "register_device":
		mac := strParam(params, "mac")
		key := strings.ToLower(strParam(params, "auth_key"))
		if len(key) != 32 {
			return nil, fmt.Errorf("auth_key must be 32 hex chars")
		}
		if _, err := hex.DecodeString(key); err != nil {
			return nil, fmt.Errorf("invalid hex auth_key")
		}
		dev := s.Store.RegisterDevice(mac, key, strParam(params, "name"), strParam(params, "ip"), true)
		return map[string]any{"ok": true, "mac": dev.MAC}, nil

	case "adopt_device":
		mac := strParam(params, "mac")
		dev := s.Store.GetDevice(mac)
		if dev == nil {
			return nil, fmt.Errorf("device not found")
		}
		var newKeyBytes [16]byte
		_, _ = io.ReadFull(rand.Reader, newKeyBytes[:])
		newKey := hex.EncodeToString(newKeyBytes[:])
		sysCfg, cfgver := cfg.BuildSystemCfg(dev, s.Store.ListWLANs(), s.Store.GetSettings())
		mgmtCfg := cfg.BuildMgmtCfg(newKey, cfgver, informURL, dev.LEDEnabled, dev.UseAESGCM)
		s.Store.UpdateDeviceConfig(mac, func(d *store.Device) {
			d.AuthKey = newKey
			d.Adopted = true
			d.DesiredCfgVersion = cfgver
		})
		s.Store.EnqueueCommand(mac, map[string]any{
			"_type":      "setparam",
			"mgmt_cfg":   mgmtCfg,
			"system_cfg": sysCfg,
			"cfgversion": cfgver,
		})
		return map[string]any{"ok": true, "cfgversion": cfgver}, nil

	case "provision_device":
		mac := strParam(params, "mac")
		ok := s.Store.UpdateDeviceConfig(mac, func(d *store.Device) {
			if _, has := params["channel_2g"]; has {
				d.Channel2G = intParam(params, "channel_2g")
			}
			if _, has := params["channel_5g"]; has {
				d.Channel5G = intParam(params, "channel_5g")
			}
			if _, has := params["led_enabled"]; has {
				d.LEDEnabled = boolParam(params, "led_enabled")
			}
			if _, has := params["led_color"]; has {
				c := strParam(params, "led_color")
				if c != "" {
					d.LEDColor = c
				}
			}
			if _, has := params["led_brightness"]; has {
				b := intParam(params, "led_brightness")
				if b < 0 {
					b = 0
				} else if b > 100 {
					b = 100
				}
				d.LEDBrightness = b
			}
		})
		if !ok {
			return nil, fmt.Errorf("device not found")
		}
		dev := s.Store.GetDevice(mac)
		sysCfg, cfgver := cfg.BuildSystemCfg(dev, s.Store.ListWLANs(), s.Store.GetSettings())
		mgmtCfg := cfg.BuildMgmtCfg(dev.AuthKey, cfgver, informURL, dev.LEDEnabled, dev.UseAESGCM)
		s.Store.UpdateDeviceConfig(mac, func(d *store.Device) { d.DesiredCfgVersion = cfgver })
		s.Store.EnqueueCommand(mac, map[string]any{
			"_type":      "setparam",
			"mgmt_cfg":   mgmtCfg,
			"system_cfg": sysCfg,
			"cfgversion": cfgver,
		})
		return map[string]any{"ok": true, "cfgversion": cfgver}, nil

	case "preview_cfg":
		mac := strParam(params, "mac")
		dev := s.Store.GetDevice(mac)
		if dev == nil {
			return nil, fmt.Errorf("device not found")
		}
		sysCfg, cfgver := cfg.BuildSystemCfg(dev, s.Store.ListWLANs(), s.Store.GetSettings())
		return map[string]any{"ok": true, "cfgversion": cfgver, "system_cfg": sysCfg}, nil

	case "device_command":
		mac := strParam(params, "mac")
		action := strParam(params, "action")
		if s.Store.GetDevice(mac) == nil {
			return nil, fmt.Errorf("device not found")
		}
		var cmd map[string]any
		switch action {
		case "reboot":
			cmd = map[string]any{"_type": "cmd", "cmd": "reboot", "reboot_type": "soft"}
		case "locate":
			cmd = map[string]any{"_type": "cmd", "cmd": "locate"}
		case "unlocate":
			cmd = map[string]any{"_type": "cmd", "cmd": "unlocate"}
		case "kick-sta":
			sta := strings.ToLower(strParam(params, "sta_mac"))
			if sta == "" {
				return nil, fmt.Errorf("sta_mac required")
			}
			cmd = map[string]any{"_type": "cmd", "cmd": "kick-sta", "mac": sta}
		case "upgrade":
			fw := strParam(params, "firmware_file")
			if fw == "" || strings.Contains(fw, "/") || strings.Contains(fw, "..") {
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
		s.Store.EnqueueCommand(mac, cmd)
		return map[string]any{"ok": true}, nil

	case "save_wlan":
		ssid := strParam(params, "ssid")
		pass := strParam(params, "passphrase")
		if ssid == "" || len(pass) < 8 {
			return nil, fmt.Errorf("ssid required and passphrase must be >= 8 chars")
		}
		band := strParam(params, "band")
		if band == "" {
			band = "both"
		}
		w := s.Store.SaveWLAN(store.WLAN{
			ID:         intParam(params, "id"),
			SSID:       ssid,
			Passphrase: pass,
			Band:       band,
			Enabled:    boolParam(params, "enabled"),
			Hidden:     boolParam(params, "hidden"),
			WPA3:       boolParam(params, "wpa3"),
		})
		return map[string]any{"ok": true, "wlan": w}, nil

	case "delete_wlan":
		id := intParam(params, "id")
		s.Store.DeleteWLAN(id)
		return map[string]any{"ok": true}, nil

	case "set_client_alias":
		mac := strParam(params, "mac")
		if mac == "" {
			return nil, fmt.Errorf("mac required")
		}
		s.Store.SetAlias(mac, strParam(params, "alias"), strParam(params, "note"))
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

func (s *Server) AutoProvisionChanged() int {
	lanIP := DetectLANIP()
	informURL := fmt.Sprintf("http://%s:%d/inform", lanIP, s.InformPort)
	wlans := s.Store.ListWLANs()
	settings := s.Store.GetSettings()
	count := 0
	for _, d := range s.Store.ListDevices() {
		if !d.Adopted || d.AuthKey == "" {
			continue
		}
		sysCfg, cfgver := cfg.BuildSystemCfg(d, wlans, settings)
		if cfgver == d.CfgVersion || cfgver == d.DesiredCfgVersion {
			continue
		}
		mgmtCfg := cfg.BuildMgmtCfg(d.AuthKey, cfgver, informURL, d.LEDEnabled, d.UseAESGCM)
		s.Store.UpdateDeviceConfig(d.MAC, func(dev *store.Device) {
			dev.DesiredCfgVersion = cfgver
		})
		s.Store.EnqueueCommand(d.MAC, map[string]any{
			"_type":      "setparam",
			"mgmt_cfg":   mgmtCfg,
			"system_cfg": sysCfg,
			"cfgversion": cfgver,
		})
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
		online := (now - d.LastSeen) <= 90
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
		devViews = append(devViews, map[string]any{
			"mac":             d.MAC,
			"name":            d.Name,
			"model":           d.Model,
			"model_display":   d.ModelDisplay,
			"ip":              d.IP,
			"version":         d.Version,
			"adopted":         d.Adopted,
			"online":          online,
			"discovered_only": false,
			"last_seen":       d.LastSeen,
			"cfgversion":      d.CfgVersion,
			"led_enabled":     d.LEDEnabled,
			"led_color":       d.LEDColor,
			"led_brightness":  d.LEDBrightness,
			"channel_2g":      d.Channel2G,
			"channel_5g":      d.Channel5G,
			"cpu":             cpu,
			"mem":             mem,
			"uptime":          uptime,
			"client_count":    clientCount,
			"channels":        channels,
			"locating":        locating,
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
				"ip":              dd.IP,
				"version":         dd.Version,
				"adopted":         false,
				"online":          true,
				"discovered_only": true,
				"default":         dd.Default,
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

	return map[string]any{
		"ok":             true,
		"server_time":    now,
		"lan_ip":         lanIP,
		"inform_url":     informURL,
		"devices":        devViews,
		"clients":        clientViews,
		"wlans":          s.Store.ListWLANs(),
		"local_firmware": firmware.ListLocal(s.FirmwareDir),
	}
}
