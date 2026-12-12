package uci

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"simpleubiquiti/internal/store"
)

func TestSyncFromUCIDeleteLastWLANAndRejectInvalid(t *testing.T) {
	dir := t.TempDir()
	uciPath := filepath.Join(dir, "simpleubiquiti")

	st, err := store.Open("")
	if err != nil {
		t.Fatal(err)
	}

	initial := `config main 'config'
	option enabled '1'
	option country_code '156'

config wlan 'home'
	option ssid 'HomeWiFi'
	option passphrase 'supersecret'
	option band 'both'
	option enabled '1'
`
	if err := os.WriteFile(uciPath, []byte(initial), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := SyncFromUCI(uciPath, st); err != nil {
		t.Fatalf("initial sync failed: %v", err)
	}
	if got := len(st.ListWLANs()); got != 1 {
		t.Fatalf("expected 1 WLAN, got %d", got)
	}

	// Invalid UCI must fail and preserve the last valid WLAN.
	invalid := `config main 'config'
	option enabled '1'

config wlan 'broken'
	option ssid 'HomeWiFi'
	option passphrase 'short'
`
	if err := os.WriteFile(uciPath, []byte(invalid), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := SyncFromUCI(uciPath, st); err == nil {
		t.Fatal("expected error for invalid passphrase")
	}
	if got := len(st.ListWLANs()); got != 1 {
		t.Fatalf("expected last valid WLAN preserved on invalid input, got %d", got)
	}

	// Deliberately deleting the last WLAN must clear it.
	noWLAN := `config main 'config'
	option enabled '1'
`
	if err := os.WriteFile(uciPath, []byte(noWLAN), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := SyncFromUCI(uciPath, st); err != nil {
		t.Fatalf("sync with 0 WLANs failed: %v", err)
	}
	if got := len(st.ListWLANs()); got != 0 {
		t.Fatalf("expected 0 WLANs after deleting last WLAN, got %d", got)
	}
}

func TestUpsertDeviceInUCIPreservesUnrelatedAndDeduplicates(t *testing.T) {
	dir := t.TempDir()
	uciPath := filepath.Join(dir, "simpleubiquiti")

	base := `config main 'config'
	option enabled '1'
	option custom_note 'keepme'
`
	if err := os.WriteFile(uciPath, []byte(base), 0o600); err != nil {
		t.Fatal(err)
	}

	dev := store.UCIDevice{
		MAC:           "D0:21:F9:F4:66:58",
		Name:          "U6M-Lab",
		AuthKey:       "0123456789abcdef0123456789abcdef",
		HasLEDEnabled: true,
		LEDEnabled:    false,
	}
	if err := UpsertDeviceInUCI(uciPath, dev); err != nil {
		t.Fatal(err)
	}
	// Upsert again with updated name — must update same section, not duplicate.
	dev.Name = "U6M-Renamed"
	if err := UpsertDeviceInUCI(uciPath, dev); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(uciPath)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	if !strings.Contains(text, "option custom_note 'keepme'") {
		t.Fatalf("unrelated UCI option was lost:\n%s", text)
	}
	if strings.Count(text, "config device ") != 1 {
		t.Fatalf("expected exactly 1 device section, got:\n%s", text)
	}
	if !strings.Contains(text, "option name 'U6M-Renamed'") {
		t.Fatalf("expected updated name in UCI:\n%s", text)
	}
}
