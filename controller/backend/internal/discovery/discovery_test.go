package discovery

import (
	"encoding/binary"
	"testing"
)

func buildTLV(tag byte, val []byte) []byte {
	out := make([]byte, 3+len(val))
	out[0] = tag
	binary.BigEndian.PutUint16(out[1:3], uint16(len(val)))
	copy(out[3:], val)
	return out
}

func TestParseDiscoveryPacketModernTags(t *testing.T) {
	var body []byte
	body = append(body, buildTLV(0x01, []byte{0xd0, 0x21, 0xf9, 0xf4, 0x66, 0x58})...)
	// Matching device MAC tuple first, followed by secondary interface tuple.
	body = append(body, buildTLV(0x02, []byte{0xd0, 0x21, 0xf9, 0xf4, 0x66, 0x58, 10, 0, 0, 159})...)
	body = append(body, buildTLV(0x02, []byte{0xde, 0xad, 0xbe, 0xef, 0x00, 0x01, 169, 254, 1, 2})...)
	body = append(body, buildTLV(0x03, []byte("U6M.6.8.2.legacy"))...)
	body = append(body, buildTLV(0x0b, []byte("U6MESHLR"))...)
	body = append(body, buildTLV(0x10, []byte{0xa6, 0x51})...)
	body = append(body, buildTLV(0x15, []byte("U6M"))...)
	body = append(body, buildTLV(0x16, []byte("6.8.2.15592"))...)
	body = append(body, buildTLV(0x17, []byte{0x00})...)
	body = append(body, buildTLV(0x18, []byte{0x01})...)

	pkt := make([]byte, 4+len(body))
	pkt[0] = 2
	pkt[1] = 6
	binary.BigEndian.PutUint16(pkt[2:4], uint16(len(body)))
	copy(pkt[4:], body)

	dev := parseDiscoveryPacket(pkt, "10.0.0.159")
	if dev == nil {
		t.Fatal("expected parsed device")
	}
	if dev.MAC != "d0:21:f9:f4:66:58" {
		t.Fatalf("mac = %s", dev.MAC)
	}
	if dev.IP != "10.0.0.159" {
		t.Fatalf("ip = %s, want 10.0.0.159 (must not overwrite with secondary tuple)", dev.IP)
	}
	if dev.Model != "U6M" || dev.SysID != 0xa651 || dev.SysIDHex != "0xa651" {
		t.Fatalf("identity = %+v", dev)
	}
	if dev.Version != "6.8.2.15592" {
		t.Fatalf("version = %s, want tag 0x16 preferred", dev.Version)
	}
	if dev.Family != "uap" || dev.Chipset != "QCA_MAPLE" || !dev.Locating {
		t.Fatalf("enriched fields = %+v", dev)
	}
}
