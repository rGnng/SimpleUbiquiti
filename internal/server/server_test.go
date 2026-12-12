package server

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"simpleubiquiti/internal/protocol"
	"simpleubiquiti/internal/store"
	"simpleubiquiti/internal/uci"
)

func sendInform(t *testing.T, h http.Handler, mac string, payload map[string]any, key []byte) map[string]any {
	t.Helper()
	raw, err := protocol.Encode(mac, payload, key, true, false)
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

func TestAdoptionSurvivesRestartAndReconcilesWLANChange(t *testing.T) {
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

	// 1. Factory AP sends Inform with default key.
	resp := sendInform(t, infH, mac, map[string]any{
		"model":      "U6M",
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

	// 2. Request adoption (and click twice to verify repeated click idempotency).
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

	// 3. AP sends next Inform with default key -> receives setparam with new key, stays pending.
	resp = sendInform(t, infH, mac, map[string]any{
		"model":      "U6M",
		"cfgversion": "0000000000000000",
	}, protocol.DefaultAuthKey[:])
	if resp["_type"] != "setparam" {
		t.Fatalf("expected setparam during adoption handoff, got %v", resp["_type"])
	}
	adoptedCfgVer, _ := resp["cfgversion"].(string)
	if st.GetDevice(mac).AdoptionState != store.AdoptionPending {
		t.Fatalf("expected state to remain pending until AP reports with new key, got %s", st.GetDevice(mac).AdoptionState)
	}

	// 4. AP applies setparam and sends Inform with the new key + matching cfgversion.
	newKeyBytes, _ := hex.DecodeString(pendingDev.PendingAuthKey)
	resp = sendInform(t, infH, mac, map[string]any{
		"model":      "U6M",
		"cfgversion": adoptedCfgVer,
	}, newKeyBytes)
	if resp["_type"] != "noop" {
		t.Fatalf("expected noop after matching cfgversion, got %v", resp["_type"])
	}
	confirmed := st.GetDevice(mac)
	if !confirmed.Adopted || confirmed.AdoptionState != store.AdoptionAdopted {
		t.Fatalf("expected confirmed adopted state, got adopted=%v state=%s", confirmed.Adopted, confirmed.AdoptionState)
	}

	// 5. Running AutoProvisionChanged 100 times with unchanged settings queues 0 changes.
	for i := 0; i < 100; i++ {
		if n := srv.AutoProvisionChanged(); n != 0 {
			t.Fatalf("iteration %d: expected 0 changes, got %d", i, n)
		}
	}

	// 6. Overview must not leak passphrase; preview_cfg must redact secrets.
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

	// 7. Simulate router reboot / empty /tmp by opening a brand-new Store from durable /etc state + UCI.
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

	// 8. Change WLAN in UCI and reload -> next Inform delivers new setparam.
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
		"cfgversion": adoptedCfgVer,
	}, newKeyBytes)
	if resp["_type"] != "setparam" {
		t.Fatalf("expected setparam after WLAN change post-reboot, got %v", resp["_type"])
	}
	if sysCfg, _ := resp["system_cfg"].(string); !strings.Contains(sysCfg, "wireless.1.ssid=OfficeWiFi-New") {
		t.Fatalf("expected updated SSID in setparam")
	}
}
