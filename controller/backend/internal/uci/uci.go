package uci

import (
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"simpleubiquiti/internal/protocol"
	"simpleubiquiti/internal/store"
)

var fileMu sync.Mutex

type Section struct {
	Type    string
	Name    string
	Options map[string]string
}

func ParseFile(path string) ([]Section, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var sections []Section
	var cur *Section

	for lineNum, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields, err := splitUCI(line)
		if err != nil {
			return nil, fmt.Errorf("uci line %d: %w", lineNum+1, err)
		}
		if len(fields) < 2 {
			return nil, fmt.Errorf("uci line %d: malformed directive %q", lineNum+1, line)
		}
		switch fields[0] {
		case "config":
			sec := Section{
				Type:    fields[1],
				Options: make(map[string]string),
			}
			if len(fields) >= 3 {
				sec.Name = fields[2]
			}
			sections = append(sections, sec)
			cur = &sections[len(sections)-1]
		case "option":
			if cur == nil || len(fields) < 3 {
				return nil, fmt.Errorf("uci line %d: malformed option", lineNum+1)
			}
			cur.Options[fields[1]] = fields[2]
		case "list":
			// Ignored for now, but syntactically valid UCI.
		default:
			return nil, fmt.Errorf("uci line %d: unknown directive %q", lineNum+1, fields[0])
		}
	}
	return sections, nil
}

func splitUCI(line string) ([]string, error) {
	var out []string
	var cur strings.Builder
	var quote rune
	inToken := false
	for _, r := range line {
		if quote != 0 {
			if r == quote {
				quote = 0
			} else {
				cur.WriteRune(r)
			}
			continue
		}
		if r == '\'' || r == '"' {
			quote = r
			inToken = true
			continue
		}
		if r == ' ' || r == '\t' {
			if inToken {
				out = append(out, cur.String())
				cur.Reset()
				inToken = false
			}
			continue
		}
		cur.WriteRune(r)
		inToken = true
	}
	if quote != 0 {
		return nil, fmt.Errorf("unterminated quote")
	}
	if inToken {
		out = append(out, cur.String())
	}
	return out, nil
}

func parseBool(v string, def bool) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "yes", "on", "enabled":
		return true
	case "0", "false", "no", "off", "disabled":
		return false
	default:
		return def
	}
}

func parseInt(v string, def int) int {
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil {
		return def
	}
	return n
}

// ParseAndValidate parses and validates the entire UCI config file into a snapshot
// without mutating any active store state.
func ParseAndValidate(path string) (store.UCISnapshot, error) {
	sections, err := ParseFile(path)
	if err != nil {
		return store.UCISnapshot{}, err
	}

	snap := store.UCISnapshot{
		Settings: store.DefaultSettings(),
		Devices:  make([]store.UCIDevice, 0),
		WLANs:    make([]store.WLAN, 0),
	}

	seenMAC := make(map[string]int)
	wlanID := 1

	for _, sec := range sections {
		switch sec.Type {
		case "main":
			if v := strings.TrimSpace(sec.Options["country_code"]); v != "" {
				snap.Settings.CountryCode = v
			}
			if v := strings.TrimSpace(sec.Options["timezone"]); v != "" {
				snap.Settings.Timezone = v
			}
			if v := strings.TrimSpace(sec.Options["ssh_username"]); v != "" {
				snap.Settings.SSHUsername = v
			}
			if v := strings.TrimSpace(sec.Options["ssh_sha512passwd"]); v != "" {
				snap.Settings.SSHSHA512 = v
			}
			if v := strings.TrimSpace(sec.Options["inform_interval"]); v != "" {
				n, err := strconv.Atoi(v)
				if err != nil || n < 5 {
					return store.UCISnapshot{}, fmt.Errorf("invalid inform_interval %q (must be >= 5)", v)
				}
				snap.Settings.InformInterval = n
			}
			if v := strings.TrimSpace(sec.Options["bind_interface"]); v != "" {
				snap.Settings.BindInterface = v
			}
			if v := strings.TrimSpace(sec.Options["advertise_ip"]); v != "" {
				snap.Settings.AdvertiseIP = v
			}

		case "device":
			rawMAC := strings.TrimSpace(sec.Options["mac"])
			if rawMAC == "" {
				return store.UCISnapshot{}, fmt.Errorf("device section %q missing mac", sec.Name)
			}
			macBytes, err := protocol.ParseMAC(rawMAC)
			if err != nil {
				return store.UCISnapshot{}, fmt.Errorf("device section %q: %w", sec.Name, err)
			}
			mac := protocol.FormatMAC(macBytes)

			key := strings.ToLower(strings.TrimSpace(sec.Options["auth_key"]))
			if key != "" {
				if len(key) != 32 {
					return store.UCISnapshot{}, fmt.Errorf("device %s: auth_key must be 32 hex chars", mac)
				}
				if _, err := hex.DecodeString(key); err != nil {
					return store.UCISnapshot{}, fmt.Errorf("device %s: invalid hex auth_key", mac)
				}
			}

			ud := store.UCIDevice{
				MAC:      mac,
				Name:     strings.TrimSpace(sec.Options["name"]),
				AuthKey:  key,
				LEDColor: strings.TrimSpace(sec.Options["led_color"]),
			}
			if v, ok := sec.Options["led_enabled"]; ok {
				ud.HasLEDEnabled = true
				ud.LEDEnabled = parseBool(v, false)
			}
			if v, ok := sec.Options["led_brightness"]; ok {
				b := parseInt(v, 80)
				if b < 0 {
					b = 0
				} else if b > 100 {
					b = 100
				}
				ud.HasBrightness = true
				ud.LEDBrightness = b
			}
			if v, ok := sec.Options["channel_2g"]; ok {
				ud.HasChannel2G = true
				ud.Channel2G = parseInt(v, 0)
			}
			if v, ok := sec.Options["channel_5g"]; ok {
				ud.HasChannel5G = true
				ud.Channel5G = parseInt(v, 0)
			}

			if idx, dup := seenMAC[mac]; dup {
				snap.Devices[idx] = ud
			} else {
				seenMAC[mac] = len(snap.Devices)
				snap.Devices = append(snap.Devices, ud)
			}

		case "wlan":
			ssid := strings.TrimSpace(sec.Options["ssid"])
			pass := sec.Options["passphrase"]
			if ssid == "" {
				return store.UCISnapshot{}, fmt.Errorf("wlan section %q missing ssid", sec.Name)
			}
			if len(pass) < 8 {
				return store.UCISnapshot{}, fmt.Errorf("wlan %q passphrase must be at least 8 chars", ssid)
			}
			band := strings.TrimSpace(sec.Options["band"])
			if band == "" {
				band = "both"
			}
			if band != "2g" && band != "5g" && band != "both" {
				return store.UCISnapshot{}, fmt.Errorf("wlan %q invalid band %q", ssid, band)
			}
			snap.WLANs = append(snap.WLANs, store.WLAN{
				ID:         wlanID,
				SSID:       ssid,
				Passphrase: pass,
				Band:       band,
				Enabled:    parseBool(sec.Options["enabled"], true),
				Hidden:     parseBool(sec.Options["hidden"], false),
				WPA3:       parseBool(sec.Options["wpa3"], false),
			})
			wlanID++
		}
	}

	return snap, nil
}

// SyncFromUCI reads /etc/config/simpleubiquiti, validates the entire snapshot,
// and atomically applies main, device, and wlan sections into Store.
func SyncFromUCI(path string, st *store.Store) error {
	fileMu.Lock()
	snap, err := ParseAndValidate(path)
	fileMu.Unlock()
	if err != nil {
		return err
	}
	return st.ApplyUCISnapshot(snap)
}

func quoteUCI(v string) string {
	return "'" + strings.ReplaceAll(v, "'", "'\\''") + "'"
}

func uciDeviceSectionName(mac string) string {
	clean := strings.ReplaceAll(strings.ToLower(mac), ":", "")
	clean = strings.ReplaceAll(clean, "-", "")
	return "dev_" + clean
}

// UpsertDeviceInUCI creates or updates a single durable `config device` section
// per normalized MAC in the UCI config file, preserving unrelated sections/options.
func UpsertDeviceInUCI(path string, dev store.UCIDevice) error {
	if path == "" {
		return nil
	}
	macBytes, err := protocol.ParseMAC(dev.MAC)
	if err != nil {
		return err
	}
	normMAC := protocol.FormatMAC(macBytes)

	fileMu.Lock()
	defer fileMu.Unlock()

	rawBytes, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}

	lines := strings.Split(string(rawBytes), "\n")
	type block struct {
		secType string
		secName string
		mac     string
		lines   []string
	}

	var preamble []string
	var blocks []block
	curIdx := -1

	for _, rawLine := range lines {
		trimmed := strings.TrimSpace(rawLine)
		if strings.HasPrefix(trimmed, "config ") {
			fields, ferr := splitUCI(trimmed)
			if ferr == nil && len(fields) >= 2 {
				b := block{secType: fields[1]}
				if len(fields) >= 3 {
					b.secName = fields[2]
				}
				b.lines = append(b.lines, rawLine)
				blocks = append(blocks, b)
				curIdx = len(blocks) - 1
				continue
			}
		}
		if curIdx < 0 {
			preamble = append(preamble, rawLine)
		} else {
			blocks[curIdx].lines = append(blocks[curIdx].lines, rawLine)
			if blocks[curIdx].secType == "device" && strings.HasPrefix(trimmed, "option ") {
				fields, ferr := splitUCI(trimmed)
				if ferr == nil && len(fields) >= 3 && fields[1] == "mac" {
					if mb, merr := protocol.ParseMAC(fields[2]); merr == nil {
						blocks[curIdx].mac = protocol.FormatMAC(mb)
					}
				}
			}
		}
	}

	// Find existing block with matching normalized MAC.
	foundIdx := -1
	for i := range blocks {
		if blocks[i].secType == "device" && blocks[i].mac == normMAC {
			foundIdx = i
			break
		}
	}

	setOption := func(b *block, key, val string) {
		prefix := "\toption " + key + " "
		for i := 1; i < len(b.lines); i++ {
			t := strings.TrimSpace(b.lines[i])
			if strings.HasPrefix(t, "option ") {
				f, ferr := splitUCI(t)
				if ferr == nil && len(f) >= 2 && f[1] == key {
					b.lines[i] = prefix + quoteUCI(val)
					return
				}
			}
		}
		// Insert before trailing blank lines.
		insertAt := len(b.lines)
		for insertAt > 1 && strings.TrimSpace(b.lines[insertAt-1]) == "" {
			insertAt--
		}
		newLine := prefix + quoteUCI(val)
		b.lines = append(b.lines[:insertAt], append([]string{newLine}, b.lines[insertAt:]...)...)
	}

	if foundIdx >= 0 {
		b := &blocks[foundIdx]
		setOption(b, "mac", normMAC)
		if dev.Name != "" {
			setOption(b, "name", dev.Name)
		}
		if len(dev.AuthKey) == 32 {
			setOption(b, "auth_key", strings.ToLower(dev.AuthKey))
		}
	} else {
		name := dev.Name
		if name == "" {
			name = normMAC
		}
		ledEnabled := "0"
		if dev.HasLEDEnabled && dev.LEDEnabled {
			ledEnabled = "1"
		}
		ledColor := dev.LEDColor
		if ledColor == "" {
			ledColor = "#0069d6"
		}
		ledBright := 80
		if dev.HasBrightness {
			ledBright = dev.LEDBrightness
		}
		newBlock := block{
			secType: "device",
			secName: uciDeviceSectionName(normMAC),
			mac:     normMAC,
			lines: []string{
				"",
				"config device " + quoteUCI(uciDeviceSectionName(normMAC)),
				"\toption mac " + quoteUCI(normMAC),
				"\toption name " + quoteUCI(name),
			},
		}
		if len(dev.AuthKey) == 32 {
			newBlock.lines = append(newBlock.lines, "\toption auth_key "+quoteUCI(strings.ToLower(dev.AuthKey)))
		}
		newBlock.lines = append(newBlock.lines,
			"\toption led_enabled "+quoteUCI(ledEnabled),
			"\toption led_color "+quoteUCI(ledColor),
			"\toption led_brightness "+quoteUCI(strconv.Itoa(ledBright)),
			"\toption channel_2g "+quoteUCI(strconv.Itoa(dev.Channel2G)),
			"\toption channel_5g "+quoteUCI(strconv.Itoa(dev.Channel5G)),
		)
		blocks = append(blocks, newBlock)
	}

	var outLines []string
	outLines = append(outLines, preamble...)
	for _, b := range blocks {
		outLines = append(outLines, b.lines...)
	}
	content := strings.TrimRight(strings.Join(outLines, "\n"), "\n") + "\n"

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(content), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
