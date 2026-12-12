package uci

import (
	"os"
	"strconv"
	"strings"

	"simpleubiquiti/internal/store"
)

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

	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := splitUCI(line)
		if len(fields) < 2 {
			continue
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
			if cur != nil && len(fields) >= 3 {
				cur.Options[fields[1]] = fields[2]
			}
		}
	}
	return sections, nil
}

func splitUCI(line string) []string {
	var out []string
	var cur strings.Builder
	var quote rune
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
			continue
		}
		if r == ' ' || r == '\t' {
			if cur.Len() > 0 {
				out = append(out, cur.String())
				cur.Reset()
			}
			continue
		}
		cur.WriteRune(r)
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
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

// SyncFromUCI reads /etc/config/simpleubiquiti and applies main, device, and wlan sections into Store.
func SyncFromUCI(path string, st *store.Store) error {
	sections, err := ParseFile(path)
	if err != nil {
		return err
	}
	var wlans []store.WLAN
	wlanID := 1
	hasWlanSection := false

	for _, sec := range sections {
		switch sec.Type {
		case "main":
			st.UpdateSettings(func(s *store.Settings) {
				if v := sec.Options["country_code"]; v != "" {
					s.CountryCode = v
				}
				if v := sec.Options["timezone"]; v != "" {
					s.Timezone = v
				}
				if v := sec.Options["ssh_username"]; v != "" {
					s.SSHUsername = v
				}
				if v := sec.Options["inform_interval"]; v != "" {
					if n := parseInt(v, 15); n >= 5 {
						s.InformInterval = n
					}
				}
			})
		case "device":
			mac := strings.ToLower(strings.TrimSpace(sec.Options["mac"]))
			if mac == "" {
				continue
			}
			key := strings.ToLower(strings.TrimSpace(sec.Options["auth_key"]))
			name := strings.TrimSpace(sec.Options["name"])
			if st.GetDevice(mac) == nil && len(key) == 32 {
				st.RegisterDevice(mac, key, name, "", true)
			}
			st.UpdateDeviceConfig(mac, func(d *store.Device) {
				if name != "" {
					d.Name = name
				}
				if len(key) == 32 {
					d.AuthKey = key
					d.Adopted = true
				}
				if v, ok := sec.Options["led_enabled"]; ok {
					d.LEDEnabled = parseBool(v, d.LEDEnabled)
				}
				if v := sec.Options["led_color"]; v != "" {
					d.LEDColor = v
				}
				if v, ok := sec.Options["led_brightness"]; ok {
					b := parseInt(v, 80)
					if b < 0 {
						b = 0
					} else if b > 100 {
						b = 100
					}
					d.LEDBrightness = b
				}
				if v, ok := sec.Options["channel_2g"]; ok {
					d.Channel2G = parseInt(v, 0)
				}
				if v, ok := sec.Options["channel_5g"]; ok {
					d.Channel5G = parseInt(v, 0)
				}
			})
		case "wlan":
			hasWlanSection = true
			ssid := strings.TrimSpace(sec.Options["ssid"])
			pass := sec.Options["passphrase"]
			if ssid == "" || len(pass) < 8 {
				continue
			}
			band := sec.Options["band"]
			if band == "" {
				band = "both"
			}
			wlans = append(wlans, store.WLAN{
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

	if hasWlanSection {
		st.ReplaceWLANs(wlans)
	}
	return nil
}
