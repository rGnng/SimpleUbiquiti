package cfg

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"

	"simpleubiquiti/internal/store"
)

//go:embed base_u6m.cfg
var baseU6MCfg string

func BuildMgmtCfg(authKeyHex, cfgVersion, informURL string, ledEnabled, useAESGCM bool) string {
	led := "false"
	if ledEnabled {
		led = "true"
	}
	gcm := "false"
	if useAESGCM {
		gcm = "true"
	}
	lines := []string{
		"mgmt.is_default=false",
		"mgmt.led_enabled=" + led,
		"mgmt.cfgversion=" + cfgVersion,
		"mgmt.authkey=" + strings.ToUpper(authKeyHex),
		"mgmt.selfrun_guest_mode=pass",
		"mgmt.capability=notif,notif-assoc-stat",
		"mgmt.use_aes_gcm=" + gcm,
		"mgmt.report_crash=false",
		"mgmt.is_setup_completed=true",
		"mgmt.servers.1.url=" + informURL,
	}
	return strings.Join(lines, "\n") + "\n"
}

func BuildSystemCfg(dev *store.Device, wlans []store.WLAN, settings store.Settings) (string, string) {
	var wlans2G, wlans5G []store.WLAN
	for _, w := range wlans {
		if !w.Enabled {
			continue
		}
		if w.Band == "2g" || w.Band == "both" {
			wlans2G = append(wlans2G, w)
		}
		if w.Band == "5g" || w.Band == "both" {
			wlans5G = append(wlans5G, w)
		}
	}

	slots := map[int]*store.WLAN{1: nil, 2: nil, 5: nil}
	if len(wlans2G) > 0 {
		w := wlans2G[0]
		slots[1] = &w
	}
	if len(wlans2G) > 1 {
		w := wlans2G[1]
		slots[2] = &w
	}
	if len(wlans5G) > 0 {
		w := wlans5G[0]
		slots[5] = &w
	}

	ledStatus := "disabled"
	if dev.LEDEnabled {
		ledStatus = "enabled"
	}
	ledBrightPct := dev.LEDBrightness
	if ledBrightPct < 0 {
		ledBrightPct = 0
	} else if ledBrightPct > 100 {
		ledBrightPct = 100
	}
	ledBright255 := 0
	if dev.LEDEnabled {
		ledBright255 = (ledBrightPct * 255) / 100
	}
	ledR, ledG, ledB := parseHexColor(dev.LEDColor)
	txMode2 := "auto"
	if dev.TxPower2G != "" && dev.TxPower2G != "auto" {
		txMode2 = "custom"
	}
	txMode5 := "auto"
	if dev.TxPower5G != "" && dev.TxPower5G != "auto" {
		txMode5 = "custom"
	}

	overrides := map[string]string{
		// Anti-telemetry / anti-spy hardening
		"unifi.feature.always_send_crash_logs": "disabled",
		"system.analytics.status":              "disabled",
		// Locale & LED
		"system.timezone":     settings.Timezone,
		"locale.timezone":     settings.Timezone,
		"radio.countrycode":   settings.CountryCode,
		"radio.1.countrycode": settings.CountryCode,
		"radio.2.countrycode": settings.CountryCode,
		"ledbar.status":        ledStatus,
		"ledbar.persistent":    "true",
		"ledbar.brightness":    strconv.Itoa(ledBright255),
		"ledbar.active":        "1",
		"ledbar.color.1.r":     strconv.Itoa(ledR),
		"ledbar.color.1.g":     strconv.Itoa(ledG),
		"ledbar.color.1.b":     strconv.Itoa(ledB),
		// Radio channels & power
		"radio.1.channel":      strconv.Itoa(dev.Channel2G),
		"radio.2.channel":      strconv.Itoa(dev.Channel5G),
		"radio.1.txpower_mode": txMode2,
		"radio.2.txpower_mode": txMode5,
	}
	if txMode2 == "custom" {
		overrides["radio.1.txpower"] = dev.TxPower2G
	}
	if txMode5 == "custom" {
		overrides["radio.2.txpower"] = dev.TxPower5G
	}
	if settings.SSHUsername != "" {
		overrides["users.1.name"] = settings.SSHUsername
	}
	if settings.SSHSHA512 != "" {
		overrides["users.1.password"] = settings.SSHSHA512
	}

	for idx, w := range slots {
		if w == nil {
			overrides[fmt.Sprintf("wireless.%d.status", idx)] = "disabled"
			overrides[fmt.Sprintf("aaa.%d.status", idx)] = "disabled"
			continue
		}
		hide := "disabled"
		if w.Hidden {
			hide = "enabled"
		}
		overrides[fmt.Sprintf("wireless.%d.status", idx)] = "enabled"
		overrides[fmt.Sprintf("wireless.%d.ssid", idx)] = w.SSID
		overrides[fmt.Sprintf("wireless.%d.hide_ssid", idx)] = hide
		overrides[fmt.Sprintf("aaa.%d.status", idx)] = "enabled"
		overrides[fmt.Sprintf("aaa.%d.ssid", idx)] = w.SSID
		overrides[fmt.Sprintf("aaa.%d.wpa.psk", idx)] = w.Passphrase
		if w.WPA3 {
			overrides[fmt.Sprintf("aaa.%d.wpa.key.1.mgmt", idx)] = "WPA-PSK SAE"
			overrides[fmt.Sprintf("aaa.%d.pmf.status", idx)] = "enabled"
			overrides[fmt.Sprintf("aaa.%d.pmf.mode", idx)] = "1"
		} else {
			overrides[fmt.Sprintf("aaa.%d.wpa.key.1.mgmt", idx)] = "WPA-PSK"
			overrides[fmt.Sprintf("aaa.%d.pmf.status", idx)] = "disabled"
			overrides[fmt.Sprintf("aaa.%d.pmf.mode", idx)] = "0"
		}
	}

	seen := make(map[string]bool, len(overrides))
	var out []string
	for _, rawLine := range strings.Split(baseU6MCfg, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "#") || !strings.Contains(line, "=") {
			out = append(out, line)
			continue
		}
		eq := strings.IndexByte(line, '=')
		k := line[:eq]
		if v, ok := overrides[k]; ok {
			out = append(out, k+"="+v)
			seen[k] = true
		} else {
			out = append(out, line)
		}
	}
	for k, v := range overrides {
		if !seen[k] {
			out = append(out, k+"="+v)
		}
	}

	text := strings.Join(out, "\n") + "\n"
	sum := sha256.Sum256([]byte(text))
	return text, hex.EncodeToString(sum[:])[:16]
}

func parseHexColor(s string) (int, int, int) {
	c := strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(c) != 6 {
		return 0, 105, 214
	}
	b, err := hex.DecodeString(c)
	if err != nil || len(b) != 3 {
		return 0, 105, 214
	}
	return int(b[0]), int(b[1]), int(b[2])
}
