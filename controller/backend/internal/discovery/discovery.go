package discovery

import (
	"encoding/binary"
	"fmt"
	"log"
	"net"
	"sync"
	"time"

	"simpleubiquiti/internal/catalog"
)

// DiscoveredDevice holds info parsed from Ubiquiti L2 Discovery (UDP 10001) TLV packets.
type DiscoveredDevice struct {
	MAC          string `json:"mac"`
	IP           string `json:"ip"`
	Model        string `json:"model"`
	ModelDisplay string `json:"model_display"`
	SysID        uint32 `json:"sysid,omitempty"`
	SysIDHex     string `json:"sysid_hex,omitempty"`
	Family       string `json:"family,omitempty"`
	Chipset      string `json:"chipset,omitempty"`
	Hostname     string `json:"hostname"`
	Version      string `json:"version"`
	Uptime       uint32 `json:"uptime,omitempty"`
	Default      bool   `json:"default"`
	Locating     bool   `json:"locating"`
	LastSeen     int64  `json:"last_seen"`
}

type Listener struct {
	mu      sync.RWMutex
	devices map[string]*DiscoveredDevice
}

func NewListener() *Listener {
	return &Listener{
		devices: make(map[string]*DiscoveredDevice),
	}
}

func (l *Listener) List() []DiscoveredDevice {
	l.mu.RLock()
	defer l.mu.RUnlock()
	now := time.Now().Unix()
	out := make([]DiscoveredDevice, 0, len(l.devices))
	for _, d := range l.devices {
		if now-d.LastSeen <= 180 {
			out = append(out, *d)
		}
	}
	return out
}

// Start listens on UDP 10001 for Ubiquiti L2 discovery broadcasts (LAN only).
func (l *Listener) Start() {
	go l.listenLoop()
	go l.probeLoop()
}

func (l *Listener) listenLoop() {
	addr := &net.UDPAddr{IP: net.IPv4zero, Port: 10001}
	conn, err := net.ListenUDP("udp4", addr)
	if err != nil {
		log.Printf("discovery udp:10001 listen failed: %v", err)
		return
	}
	defer conn.Close()
	buf := make([]byte, 4096)
	for {
		n, src, err := conn.ReadFromUDP(buf)
		if err != nil {
			continue
		}
		if dev := parseDiscoveryPacket(buf[:n], src.IP.String()); dev != nil {
			l.record(dev)
		}
	}
}

func (l *Listener) record(dev *DiscoveredDevice) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now().Unix()
	for k, v := range l.devices {
		if now-v.LastSeen > 180 {
			delete(l.devices, k)
		}
	}
	l.devices[dev.MAC] = dev
}

// probeLoop sends a standard 4-byte LAN broadcast discovery probe on UDP 10001
// so newly plugged-in Ubiquiti devices announce themselves immediately.
func (l *Listener) probeLoop() {
	probe := []byte{0x01, 0x00, 0x00, 0x00}
	dst := &net.UDPAddr{IP: net.IPv4bcast, Port: 10001}
	sendProbe := func() {
		conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4zero, Port: 0})
		if err != nil {
			return
		}
		defer conn.Close()
		_, _ = conn.WriteToUDP(probe, dst)
		_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		buf := make([]byte, 4096)
		for {
			n, src, err := conn.ReadFromUDP(buf)
			if err != nil {
				break
			}
			if dev := parseDiscoveryPacket(buf[:n], src.IP.String()); dev != nil {
				l.record(dev)
			}
		}
	}

	sendProbe()
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		sendProbe()
	}
}

func parseDiscoveryPacket(data []byte, srcIP string) *DiscoveredDevice {
	// Ubiquiti discovery response header: 4 bytes: version(1), cmd(1), len(2)
	if len(data) < 4 {
		return nil
	}
	ver := data[0]
	if ver != 1 && ver != 2 {
		return nil
	}
	payloadLen := int(binary.BigEndian.Uint16(data[2:4]))
	if payloadLen == 0 || len(data) < 4+payloadLen {
		return nil
	}

	dev := &DiscoveredDevice{
		IP:       srcIP,
		LastSeen: time.Now().Unix(),
	}

	type ipTuple struct {
		mac string
		ip  string
	}
	var tuples []ipTuple
	var tag03Ver, tag16Ver string
	var tag0CModel, tag15Model string

	pos := 4
	end := 4 + payloadLen
	for pos+3 <= end {
		t := data[pos]
		l := int(binary.BigEndian.Uint16(data[pos+1 : pos+3]))
		pos += 3
		if pos+l > end {
			return nil // reject truncated/malformed TLV packet
		}
		val := data[pos : pos+l]
		pos += l

		switch t {
		case 0x01: // HW Addr (6 bytes)
			if len(val) == 6 {
				dev.MAC = fmt.Sprintf("%02x:%02x:%02x:%02x:%02x:%02x", val[0], val[1], val[2], val[3], val[4], val[5])
			}
		case 0x02: // IP Info (6-byte MAC + 4-byte IP)
			if len(val) == 10 {
				ifMAC := fmt.Sprintf("%02x:%02x:%02x:%02x:%02x:%02x", val[0], val[1], val[2], val[3], val[4], val[5])
				ifIP := net.IP(val[6:10]).String()
				tuples = append(tuples, ipTuple{mac: ifMAC, ip: ifIP})
			}
		case 0x03: // Firmware/platform text (fallback)
			tag03Ver = string(val)
		case 0x0a: // Uptime (4-byte big-endian)
			if len(val) == 4 {
				dev.Uptime = binary.BigEndian.Uint32(val)
			}
		case 0x0b: // Hostname
			dev.Hostname = string(val)
		case 0x0c: // Platform/model short (fallback)
			tag0CModel = string(val)
		case 0x10: // Numeric system ID (2 or 4 bytes big-endian)
			if len(val) == 2 {
				dev.SysID = uint32(binary.BigEndian.Uint16(val))
			} else if len(val) == 4 {
				dev.SysID = binary.BigEndian.Uint32(val)
			}
		case 0x14: // Model long / display
			dev.ModelDisplay = string(val)
		case 0x15: // Model code (preferred)
			tag15Model = string(val)
		case 0x16: // Dedicated firmware version (preferred)
			tag16Ver = string(val)
		case 0x17: // Default (factory reset) flag
			if len(val) >= 1 {
				dev.Default = val[0] != 0
			}
		case 0x18: // Locating flag
			if len(val) >= 1 {
				dev.Locating = val[0] != 0
			}
		}
	}

	if dev.MAC == "" && len(tuples) > 0 {
		dev.MAC = tuples[0].mac
	}
	if dev.MAC == "" {
		return nil
	}

	// Prefer IP tuple whose interface MAC matches the device MAC; otherwise first tuple.
	matchedIP := ""
	for _, tp := range tuples {
		if tp.mac == dev.MAC {
			matchedIP = tp.ip
			break
		}
	}
	if matchedIP != "" {
		dev.IP = matchedIP
	} else if len(tuples) > 0 && dev.IP == "" {
		dev.IP = tuples[0].ip
	}

	if tag15Model != "" {
		dev.Model = tag15Model
	} else {
		dev.Model = tag0CModel
	}
	if tag16Ver != "" {
		dev.Version = tag16Ver
	} else {
		dev.Version = tag03Ver
	}
	if dev.SysID != 0 {
		dev.SysIDHex = catalog.FormatSysID(dev.SysID)
	}

	if idRes := catalog.Identify(dev.Model, dev.SysID); idRes.Profile != nil && !idRes.Conflict {
		dev.Family = idRes.Profile.Family
		dev.Chipset = idRes.Profile.Chipset
		if dev.Model == "" {
			dev.Model = idRes.Profile.Model
		}
		if dev.ModelDisplay == "" {
			if idRes.Profile.SKU != "" {
				dev.ModelDisplay = idRes.Profile.SKU
			} else {
				dev.ModelDisplay = idRes.Profile.Model
			}
		}
	}
	if dev.ModelDisplay == "" {
		dev.ModelDisplay = dev.Model
	}
	return dev
}
