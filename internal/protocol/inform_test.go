package protocol

import (
	"encoding/binary"
	"testing"
)

func TestEncodeDecodeGCMAndCBCAndFlags(t *testing.T) {
	mac := "d0:21:f9:f4:66:58"
	key := DefaultAuthKey[:]
	payload := map[string]any{"model": "U6M", "sysid": float64(0xa651)}

	for _, tc := range []struct {
		name   string
		useGCM bool
		zlib   bool
		ver    uint32
	}{
		{"GCM_raw_v1", true, false, 1},
		{"GCM_zlib_v1", true, true, 1},
		{"CBC_raw_v0", false, false, 0},
		{"CBC_zlib_v0", false, true, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := EncodeWithVersion(mac, tc.ver, payload, key, tc.useGCM, tc.zlib)
			if err != nil {
				t.Fatalf("encode failed: %v", err)
			}
			pkt, err := Decode(raw, key)
			if err != nil {
				t.Fatalf("decode failed: %v", err)
			}
			if pkt.Header.PacketVersion != tc.ver {
				t.Fatalf("version = %d, want %d", pkt.Header.PacketVersion, tc.ver)
			}
			if pkt.Payload["model"] != "U6M" {
				t.Fatalf("model = %v", pkt.Payload["model"])
			}
		})
	}

	// Reject unencrypted packet.
	raw, _ := Encode(mac, payload, key, true, false)
	raw[15] &^= FlagEncrypted
	if _, err := Decode(raw, key); err == nil {
		t.Fatal("expected unencrypted packet to be rejected")
	}

	// Reject simultaneous zlib + snappy flags.
	raw2, _ := Encode(mac, payload, key, true, true)
	binary.BigEndian.PutUint16(raw2[14:16], FlagEncrypted|FlagAESGCM|FlagZlib|FlagSnappy)
	if _, err := Decode(raw2, key); err == nil {
		t.Fatal("expected simultaneous zlib+snappy flags to be rejected")
	}
}
