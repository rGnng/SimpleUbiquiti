package server

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"simpleubiquiti/internal/protocol"
	"simpleubiquiti/internal/store"
	"simpleubiquiti/internal/uci"
)

func sendInform(t *testing.T, h http.Handler, mac string, payload map[string]any, key []byte) map[string]any {
	t.Helper()
	raw, err := protocol.EncodeWithVersion(mac, 1, payload, key, true, false)
	if err != nil {
		t.Fatalf("encode inform failed: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/inform", bytes.NewReader(raw))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("inform HTTP %d: %s", rec.Code, rec.Body.String())
	}
	respPkt, err := protocol.Decode(rec.Body.Bytes(), key)
	if err != nil {
		t.Fatalf("decode inform response failed: %v", err)
	}
	if respPkt.Header.PacketVersion != 1 {
		t.Fatalf("response packet version = %d, want 1", respPkt.Header.PacketVersion)
	}
	stUTC, ok := respPkt.Payload["server_time_in_utc"].(string)
	if !ok || stUTC == "" {
		t.Fatalf("missing server_time_in_utc string in reply: %+v", respPkt.Payload)
	}
	if _, err := strconv.ParseInt(stUTC, 10, 64); err != nil {
		t.Fatalf("invalid server_time_in_utc %q: %v", stUTC, err)
	}
	return respPkt.Payload
}

func callRPC(t *testing.T, h http.Handler, method string, body map[string]any) map[string]any {
	t.Helper()
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/rpc/"+method, bytes.NewReader(b))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode rpc %s response failed: %v", method, err)
	}
	return out
}

func TestTwoPhaseAdoptionCommandsSwitchAndRestart(t *testing.T) {
	etcDir := t.TempDir()
	statePath := filepath.Join(etcDir, "simpleubiquiti", "state.json")
	uciPath := filepath.Join(etcDir, "config", "simpleubiquiti")
	fwDir := filepath.Join(t.TempDir(), "firmware")

	if err := os.MkdirAll(filepath.Dir(uciPath), 0o755); err != nil {
		t.Fatal(err)
	}
	initialUCI := `config main 'config'
	option enabled '1'
	option country_code '156'

config wlan 'main'
	option ssid 'OfficeWiFi'
	option passphrase 'secretpassphrase'
	option band 'both'
	option enabled '1'
`
	if err := os.WriteFile(uciPath, []byte(initialUCI), 0o600); err != nil {
		t.Fatal(err)
	}

	st, err := store.Open(statePath)
	if err != nil {
		t.Fatal(err)
	}
	if err := uci.SyncFromUCI(uciPath, st); err != nil {
		t.Fatal(err)
	}

	srv := &Server{
		Store:       st,
		FirmwareDir: fwDir,
		UCIPath:     uciPath,
		InformPort:  8080,
	}
	infH := srv.InformHandler()
	rpcH := srv.LocalAPIHandler()

	mac := "d0:21:f9:f4:66:58"

	// 1. Factory U6M (sysid 0xa651) sends Inform with default key.
	resp := sendInform(t, infH, mac, map[string]any{
		"model":      "U6M",
		"sysid":      float64(0xa651),
		"hostname":   "U6M-Test",
		"ip":         "10.0.0.159",
		"version":    "6.8.2",
		"cfgversion": "0000000000000000",
	}, protocol.DefaultAuthKey[:])
	if resp["_type"] != "noop" {
		t.Fatalf("expected noop for unadopted AP, got %v", resp["_type"])
	}

	// Unadopted AP must reject normal device commands.
	cmdRes := callRPC(t, rpcH, "device_command", map[string]any{"mac": mac, "action": "locate"})
	if ok, _ := cmdRes["ok"].(bool); ok {
		t.Fatal("expected device_command to fail for unadopted device")
	}

	// 2. Request adoption (repeated click must not rotate key).
	adoptRes1 := callRPC(t, rpcH, "adopt_device", map[string]any{"mac": mac})
	if ok, _ := adoptRes1["ok"].(bool); !ok {
		t.Fatalf("adopt_device failed: %v", adoptRes1)
	}
	pendingDev := st.GetDevice(mac)
	if pendingDev.AdoptionState != store.AdoptionPending || len(pendingDev.PendingAuthKey) != 32 {
		t.Fatalf("expected pending adoption state with 32-char key, got state=%s key=%q", pendingDev.AdoptionState, pendingDev.PendingAuthKey)
	}
	adoptRes2 := callRPC(t, rpcH, "adopt_device", map[string]any{"mac": mac})
	if ok, _ := adoptRes2["ok"].(bool); !ok {
		t.Fatalf("second adopt_device failed: %v", adoptRes2)
	}
	if st.GetDevice(mac).PendingAuthKey != pendingDev.PendingAuthKey {
		t.Fatal("repeated adopt_device rotated pending key mid-handoff")
	}

	// 3. Phase 1: AP sends Inform with default key -> receives management-only setparam (NO system_cfg / NO WLAN secrets!).
	resp = sendInform(t, infH, mac, map[string]any{
		"model":      "U6M",
		"sysid":      float64(0xa651),
		"cfgversion": "0000000000000000",
	}, protocol.DefaultAuthKey[:])
	if resp["_type"] != "setparam" {
		t.Fatalf("expected setparam during Phase 1 handoff, got %v", resp["_type"])
	}
	if _, hasSysCfg := resp["system_cfg"]; hasSysCfg {
		t.Fatal("Phase 1 handoff under default key must NOT include system_cfg")
	}
	mgmtCfg, _ := resp["mgmt_cfg"].(string)
	if !strings.Contains(mgmtCfg, "authkey="+strings.ToUpper(pendingDev.PendingAuthKey)) || !strings.Contains(mgmtCfg, "led_enabled=false") {
		t.Fatalf("unexpected bare mgmt_cfg: %s", mgmtCfg)
	}
	if strings.Contains(mgmtCfg, "mgmt.authkey=") {
		t.Fatalf("mgmt_cfg must use bare keys, got: %s", mgmtCfg)
	}
	if st.GetDevice(mac).AdoptionState != store.AdoptionPending {
		t.Fatalf("expected state to remain pending until AP reports with new key, got %s", st.GetDevice(mac).AdoptionState)
	}

	// 4. Phase 2: AP switches to new key and sends Inform -> ownership confirmed, full system_cfg delivered!
	newKeyBytes, _ := hex.DecodeString(pendingDev.PendingAuthKey)
	resp = sendInform(t, infH, mac, map[string]any{
		"model":      "U6M",
		"sysid":      float64(0xa651),
		"cfgversion": "0000000000000001",
	}, newKeyBytes)
	if resp["_type"] != "setparam" {
		t.Fatalf("expected Phase 2 full setparam after key confirmation, got %v", resp["_type"])
	}
	if sysCfg, _ := resp["system_cfg"].(string); !strings.Contains(sysCfg, "wireless.1.ssid=OfficeWiFi") {
		t.Fatal("expected full system_cfg with OfficeWiFi in Phase 2")
	}
	adoptedCfgVer, _ := resp["cfgversion"].(string)
	confirmed := st.GetDevice(mac)
	if !confirmed.Adopted || confirmed.AdoptionState != store.AdoptionAdopted {
		t.Fatalf("expected confirmed adopted state, got adopted=%v state=%s", confirmed.Adopted, confirmed.AdoptionState)
	}

	// 5. Phase 3: AP acknowledges full cfgversion -> noop.
	resp = sendInform(t, infH, mac, map[string]any{
		"model":      "U6M",
		"sysid":      float64(0xa651),
		"cfgversion": adoptedCfgVer,
		"vap_table": []any{
			map[string]any{"essid": "OfficeWiFi", "radio": "na", "channel": float64(64)},
		},
	}, newKeyBytes)
	if resp["_type"] != "noop" {
		t.Fatalf("expected noop after matching cfgversion, got %v", resp["_type"])
	}

	// 6. inform_as_notif must not erase existing live channels.
	resp = sendInform(t, infH, mac, map[string]any{
		"inform_as_notif": true,
		"notif_reason":    "event",
	}, newKeyBytes)
	if resp["_type"] != "noop" {
		t.Fatalf("expected noop for inform_as_notif, got %v", resp["_type"])
	}
	if cur := st.GetDevice(mac); cur.Live == nil || len(cur.Live.Channels) == 0 {
		t.Fatal("inform_as_notif wiped live metrics")
	}

	// 7. Wire commands: locate -> set-locate, unlocate -> unset-locate, reboot -> _type=reboot.
	callRPC(t, rpcH, "device_command", map[string]any{"mac": mac, "action": "locate"})
	resp = sendInform(t, infH, mac, map[string]any{"cfgversion": adoptedCfgVer}, newKeyBytes)
	if resp["_type"] != "cmd" || resp["cmd"] != "set-locate" {
		t.Fatalf("locate wire payload = %+v, want cmd=set-locate", resp)
	}
	callRPC(t, rpcH, "device_command", map[string]any{"mac": mac, "action": "unlocate"})
	resp = sendInform(t, infH, mac, map[string]any{"cfgversion": adoptedCfgVer}, newKeyBytes)
	if resp["_type"] != "cmd" || resp["cmd"] != "unset-locate" {
		t.Fatalf("unlocate wire payload = %+v, want cmd=unset-locate", resp)
	}
	callRPC(t, rpcH, "device_command", map[string]any{"mac": mac, "action": "reboot"})
	resp = sendInform(t, infH, mac, map[string]any{"cfgversion": adoptedCfgVer}, newKeyBytes)
	if resp["_type"] != "reboot" || resp["reboot_type"] != "soft" {
		t.Fatalf("reboot wire payload = %+v, want _type=reboot", resp)
	}

	// 8. Switch observation mode: USMINI2 (0xed31) reports port_table, never allowed for AP provisioning.
	swMAC := "aa:bb:cc:dd:ee:01"
	sendInform(t, infH, swMAC, map[string]any{
		"model": "USMINI2",
		"sysid": float64(0xed31),
		"ip":    "10.0.0.160",
		"port_table": []any{
			map[string]any{"port_idx": float64(1), "name": "Port 1", "up": true, "speed": float64(1000), "is_uplink": true},
			map[string]any{"port_idx": float64(2), "name": "Port 2", "up": false, "speed": float64(0)},
		},
	}, protocol.DefaultAuthKey[:])
	swDev := st.GetDevice(swMAC)
	if swDev.Family != "usw" || swDev.Chipset != "ESPRESSIF" || swDev.Live == nil || len(swDev.Live.Ports) != 2 {
		t.Fatalf("unexpected switch observation: %+v", swDev)
	}
	if adoptSw := callRPC(t, rpcH, "adopt_device", map[string]any{"mac": swMAC}); adoptSw["ok"] == true {
		t.Fatalf("expected monitoring-only switch to refuse U6M provisioning adoption, got %+v", adoptSw)
	}

	// 9. Running AutoProvisionChanged 100 times with unchanged settings queues 0 changes.
	for i := 0; i < 100; i++ {
		if n := srv.AutoProvisionChanged(); n != 0 {
			t.Fatalf("iteration %d: expected 0 changes, got %d", i, n)
		}
	}

	// 10. Overview must not leak passphrase; preview_cfg must redact secrets.
	ov := callRPC(t, rpcH, "overview", nil)
	ovJSON, _ := json.Marshal(ov)
	if strings.Contains(string(ovJSON), "secretpassphrase") {
		t.Fatalf("overview leaked WLAN passphrase")
	}
	prev := callRPC(t, rpcH, "preview_cfg", map[string]any{"mac": mac})
	prevCfg, _ := prev["system_cfg"].(string)
	if strings.Contains(prevCfg, "secretpassphrase") {
		t.Fatalf("preview_cfg leaked WLAN passphrase")
	}

	// 11. Simulate router reboot / empty /tmp by opening a brand-new Store from durable /etc state + UCI.
	st2, err := store.Open(statePath)
	if err != nil {
		t.Fatalf("reopen durable state failed: %v", err)
	}
	if err := uci.SyncFromUCI(uciPath, st2); err != nil {
		t.Fatalf("resync UCI after restart failed: %v", err)
	}
	srv2 := &Server{
		Store:       st2,
		FirmwareDir: filepath.Join(t.TempDir(), "empty-tmp-firmware"),
		UCIPath:     uciPath,
		InformPort:  8080,
	}
	devAfterReboot := st2.GetDevice(mac)
	if devAfterReboot == nil || !devAfterReboot.Adopted || devAfterReboot.AuthKey != confirmed.AuthKey {
		t.Fatalf("device ownership lost after restart: %+v", devAfterReboot)
	}

	// 12. Change WLAN in UCI and reload -> next Inform delivers new setparam.
	updatedUCI, _ := os.ReadFile(uciPath)
	changed := strings.ReplaceAll(string(updatedUCI), "OfficeWiFi", "OfficeWiFi-New")
	if err := os.WriteFile(uciPath, []byte(changed), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := uci.SyncFromUCI(uciPath, st2); err != nil {
		t.Fatal(err)
	}
	if n := srv2.AutoProvisionChanged(); n != 1 {
		t.Fatalf("expected 1 device marked for reconcile after WLAN change, got %d", n)
	}
	resp = sendInform(t, srv2.InformHandler(), mac, map[string]any{
		"model":      "U6M",
		"sysid":      float64(0xa651),
		"cfgversion": adoptedCfgVer,
	}, newKeyBytes)
	if resp["_type"] != "setparam" {
		t.Fatalf("expected setparam after WLAN change post-reboot, got %v", resp["_type"])
	}
	if sysCfg, _ := resp["system_cfg"].(string); !strings.Contains(sysCfg, "wireless.1.ssid=OfficeWiFi-New") {
		t.Fatalf("expected updated SSID in setparam")
	}
}
