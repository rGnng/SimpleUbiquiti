package discovery

import (
	"encoding/binary"
	"fmt"
	"log"
	"net"
	"sync"
	"time"
)

// DiscoveredDevice holds info parsed from Ubiquiti L2 Discovery (UDP 10001) TLV packets.
type DiscoveredDevice struct {
	MAC          string `json:"mac"`
	IP           string `json:"ip"`
	Model        string `json:"model"`
	ModelDisplay string `json:"model_display"`
	Hostname     string `json:"hostname"`
	Version      string `json:"version"`
	Default      bool   `json:"default"`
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
				l.mu.Lock()
				l.devices[dev.MAC] = dev
				l.mu.Unlock()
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

	pos := 4
	end := 4 + payloadLen
	for pos+3 <= end {
		t := data[pos]
		l := int(binary.BigEndian.Uint16(data[pos+1 : pos+3]))
		pos += 3
		if pos+l > end {
			break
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
				if dev.MAC == "" {
					dev.MAC = fmt.Sprintf("%02x:%02x:%02x:%02x:%02x:%02x", val[0], val[1], val[2], val[3], val[4], val[5])
				}
				dev.IP = net.IP(val[6:10]).String()
			}
		case 0x03: // Firmware version
			dev.Version = string(val)
		case 0x0b: // Hostname
			dev.Hostname = string(val)
		case 0x0c: // Model short
			dev.Model = string(val)
		case 0x14: // Model long / display
			dev.ModelDisplay = string(val)
		case 0x17: // Default (factory reset) flag
			if len(val) >= 1 {
				dev.Default = val[0] != 0
			}
		}
	}

	if dev.MAC == "" {
		return nil
	}
	if dev.ModelDisplay == "" {
		dev.ModelDisplay = dev.Model
	}
	return dev
}
