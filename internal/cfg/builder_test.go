package cfg

import (
	"strings"
	"testing"

	"simpleubiquiti/internal/store"
)

func TestBuildSystemCfgDeterministicAndDualBandSlots(t *testing.T) {
	dev := &store.Device{
		MAC:           "d0:21:f9:f4:66:58",
		Model:         "U6M",
		LEDEnabled:    false,
		LEDColor:      "#0069d6",
		LEDBrightness: 80,
		Channel2G:     11,
		Channel5G:     64,
		TxPower2G:     "auto",
		TxPower5G:     "auto",
	}
	wlans := []store.WLAN{
		{ID: 1, SSID: "AlphaNet", Passphrase: "password1111", Band: "both", Enabled: true, WPA3: false},
		{ID: 2, SSID: "BetaNet", Passphrase: "password2222", Band: "both", Enabled: true, WPA3: true},
	}
	settings := store.DefaultSettings()

	firstCfg, firstVer, err := BuildSystemCfg(dev, wlans, settings)
	if err != nil {
		t.Fatalf("BuildSystemCfg failed: %v", err)
	}
	for i := 0; i < 100; i++ {
		gotCfg, gotVer, err := BuildSystemCfg(dev, wlans, settings)
		if err != nil {
			t.Fatalf("iteration %d failed: %v", i, err)
		}
		if gotVer != firstVer || gotCfg != firstCfg {
			t.Fatalf("non-deterministic output at iteration %d: ver %s vs %s", i, gotVer, firstVer)
		}
	}

	// Both SSIDs must appear on both 2.4G (1,2) and 5G (5,6).
	checks := []string{
		"wireless.1.ssid=AlphaNet",
		"wireless.2.ssid=BetaNet",
		"wireless.5.ssid=AlphaNet",
		"wireless.6.ssid=BetaNet",
		"aaa.2.wpa3.support=enabled",
		"aaa.2.sae.psk.1.psk=password2222",
		"aaa.6.wpa3.support=enabled",
		"aaa.6.sae.psk.1.psk=password2222",
		"mesh.status=disabled",
		"syslog.remote.status=disabled",
		"netconsole.status=disabled",
		"wireless.3.status=disabled",
		"wireless.4.status=disabled",
		"wireless.7.status=disabled",
		// LED disabled must keep non-zero brightness so locate flashes visibly.
		"ledbar.status=disabled",
		"ledbar.brightness=204",
	}
	for _, want := range checks {
		if !strings.Contains(firstCfg, want+"\n") {
			t.Errorf("expected %q in rendered config", want)
		}
	}

	// Ensure no template placeholders or inherited remote logging remain.
	forbidden := []string{
		"$6$placeholder$",
		"changeme1234",
		"192.168.1.1",
		"mesh.psk=",
		"syslog.remote.key=",
	}
	for _, bad := range forbidden {
		if strings.Contains(firstCfg, bad) {
			t.Errorf("unexpected template remnant %q in rendered config", bad)
		}
	}

	// Redaction must mask all passphrases.
	redacted := RedactSystemCfg(firstCfg)
	if strings.Contains(redacted, "password1111") || strings.Contains(redacted, "password2222") {
		t.Errorf("RedactSystemCfg leaked WLAN passphrase")
	}
}

func TestBuildSystemCfgValidation(t *testing.T) {
	settings := store.DefaultSettings()

	// Unsupported model rejected.
	if _, _, err := BuildSystemCfg(&store.Device{MAC: "aa:bb:cc:dd:ee:ff", Model: "U7PG2"}, nil, settings); err == nil {
		t.Fatal("expected error for unsupported model")
	}

	// More than 2 WLANs on 5G rejected.
	wlans := []store.WLAN{
		{ID: 1, SSID: "One", Passphrase: "password1", Band: "5g", Enabled: true},
		{ID: 2, SSID: "Two", Passphrase: "password2", Band: "5g", Enabled: true},
		{ID: 3, SSID: "Three", Passphrase: "password3", Band: "5g", Enabled: true},
	}
	if _, _, err := BuildSystemCfg(&store.Device{MAC: "aa:bb:cc:dd:ee:ff", Model: "U6M"}, wlans, settings); err == nil {
		t.Fatal("expected error for >2 WLANs on 5G")
	}
}
