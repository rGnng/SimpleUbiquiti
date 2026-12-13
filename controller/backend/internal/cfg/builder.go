package cfg

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"simpleubiquiti/internal/catalog"
	"simpleubiquiti/internal/store"
)

//go:embed base_u6m.cfg
var baseU6MCfg string

// SupportsModel reports whether the embedded configuration profile supports the given AP model and sysid.
func SupportsModel(model string) bool {
	ok, _ := catalog.SupportsProvisioning(model, 0)
	return ok
}

// BuildMgmtCfg renders the UniFi management configuration payload using bare keys
// matching UniFi Network 10.6.109's wire format.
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
		"cfgversion=" + cfgVersion,
		"led_enabled=" + led,
		"selfrun_guest_mode=pass",
		"capability=notif,notif-assoc-stat",
		"use_aes_gcm=" + gcm,
		"report_crash=false",
	}
	if strings.TrimSpace(authKeyHex) != "" {
		lines = append(lines, "authkey="+strings.ToUpper(strings.TrimSpace(authKeyHex)))
	}
	if strings.TrimSpace(informURL) != "" {
		lines = append(lines, "inform_url="+strings.TrimSpace(informURL))
	}
	return strings.Join(lines, "\n") + "\n"
}

func BuildSystemCfg(dev *store.Device, wlans []store.WLAN, settings store.Settings) (string, string, error) {
	if dev == nil {
		return "", "", fmt.Errorf("device is required")
	}
	if dev.IdentityConflict {
		return "", "", fmt.Errorf("device identity conflict: %s", dev.IdentityNote)
	}
	if ok, reason := catalog.SupportsProvisioning(dev.Model, dev.SysID); !ok {
		return "", "", fmt.Errorf("%s", reason)
	}

	var wlans2G, wlans5G []store.WLAN
	for _, w := range wlans {
		if !w.Enabled {
			continue
		}
		switch w.Band {
		case "2g":
			wlans2G = append(wlans2G, w)
		case "5g":
			wlans5G = append(wlans5G, w)
		case "both":
			wlans2G = append(wlans2G, w)
			wlans5G = append(wlans5G, w)
		default:
			return "", "", fmt.Errorf("unsupported WLAN band %q for SSID %q", w.Band, w.SSID)
		}
	}

	if len(wlans2G) > 2 {
		return "", "", fmt.Errorf("2.4 GHz band capacity exceeded: %d enabled WLANs (max 2)", len(wlans2G))
	}
	if len(wlans5G) > 2 {
		return "", "", fmt.Errorf("5 GHz band capacity exceeded: %d enabled WLANs (max 2)", len(wlans5G))
	}

	slotOrder := []int{1, 2, 5, 6}
	slots := map[int]*store.WLAN{1: nil, 2: nil, 5: nil, 6: nil}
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
	if len(wlans5G) > 1 {
		w := wlans5G[1]
		slots[6] = &w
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
	ledBright255 := (ledBrightPct * 255) / 100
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
		"ledbar.status":       ledStatus,
		"ledbar.persistent":   "true",
		"ledbar.brightness":   strconv.Itoa(ledBright255),
		"ledbar.active":       "1",
		"ledbar.color.1.r":    strconv.Itoa(ledR),
		"ledbar.color.1.g":    strconv.Itoa(ledG),
		"ledbar.color.1.b":    strconv.Itoa(ledB),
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

	for _, idx := range slotOrder {
		w := slots[idx]
		if w == nil {
			overrides[fmt.Sprintf("wireless.%d.status", idx)] = "disabled"
			overrides[fmt.Sprintf("wireless.%d.ssid", idx)] = ""
			overrides[fmt.Sprintf("aaa.%d.status", idx)] = "disabled"
			overrides[fmt.Sprintf("aaa.%d.ssid", idx)] = ""
			continue
		}
		hideBool := "false"
		if w.Hidden {
			hideBool = "true"
		}
		overrides[fmt.Sprintf("wireless.%d.status", idx)] = "enabled"
		overrides[fmt.Sprintf("wireless.%d.ssid", idx)] = w.SSID
		overrides[fmt.Sprintf("wireless.%d.hide_ssid", idx)] = hideBool
		overrides[fmt.Sprintf("aaa.%d.status", idx)] = "enabled"
		overrides[fmt.Sprintf("aaa.%d.ssid", idx)] = w.SSID
		overrides[fmt.Sprintf("aaa.%d.hide_ssid", idx)] = hideBool
		overrides[fmt.Sprintf("aaa.%d.wpa.psk", idx)] = w.Passphrase
		if w.WPA3 {
			overrides[fmt.Sprintf("aaa.%d.wpa3.support", idx)] = "enabled"
			overrides[fmt.Sprintf("aaa.%d.wpa3.transition", idx)] = "enabled"
			overrides[fmt.Sprintf("aaa.%d.wpa.key.1.mgmt", idx)] = "WPA-PSK SAE"
			overrides[fmt.Sprintf("aaa.%d.sae.anti_clogging", idx)] = "5"
			overrides[fmt.Sprintf("aaa.%d.sae.sync", idx)] = "5"
			overrides[fmt.Sprintf("aaa.%d.sae.psk.1.psk", idx)] = w.Passphrase
			overrides[fmt.Sprintf("aaa.%d.sae.psk.1.mac", idx)] = "ff:ff:ff:ff:ff:ff"
			overrides[fmt.Sprintf("aaa.%d.pmf.status", idx)] = "enabled"
			overrides[fmt.Sprintf("aaa.%d.pmf.mode", idx)] = "1"
		} else {
			overrides[fmt.Sprintf("aaa.%d.wpa3.support", idx)] = "disabled"
			overrides[fmt.Sprintf("aaa.%d.wpa3.transition", idx)] = "disabled"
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

	extraKeys := make([]string, 0, len(overrides))
	for k := range overrides {
		if !seen[k] {
			extraKeys = append(extraKeys, k)
		}
	}
	sort.Strings(extraKeys)
	for _, k := range extraKeys {
		out = append(out, k+"="+overrides[k])
	}

	text := strings.Join(out, "\n") + "\n"
	sum := sha256.Sum256([]byte(text))
	return text, hex.EncodeToString(sum[:])[:16], nil
}

// RedactSystemCfg masks secret values in a rendered system.cfg for preview responses.
func RedactSystemCfg(sysCfg string) string {
	lines := strings.Split(sysCfg, "\n")
	for i, line := range lines {
		eq := strings.IndexByte(line, '=')
		if eq <= 0 {
			continue
		}
		k := line[:eq]
		if isSecretKey(k) {
			lines[i] = k + "=<redacted>"
		}
	}
	return strings.Join(lines, "\n")
}

func isSecretKey(k string) bool {
	return k == "authkey" ||
		strings.HasSuffix(k, ".psk") ||
		strings.HasSuffix(k, ".password") ||
		strings.HasSuffix(k, ".authkey") ||
		strings.HasSuffix(k, ".key") ||
		strings.HasSuffix(k, ".iapp_key")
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
