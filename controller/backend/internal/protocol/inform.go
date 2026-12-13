package protocol

import (
	"bytes"
	"compress/zlib"
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

const (
	HeaderSize      = 40
	MaxDecodedBytes = 4 * 1024 * 1024
	FlagEncrypted   = 0x01
	FlagZlib        = 0x02
	FlagSnappy      = 0x04
	FlagAESGCM      = 0x08
)

type KeyKind int

const (
	KeyKindDefault KeyKind = iota
	KeyKindConfirmed
	KeyKindPending
)

var (
	Magic          = [4]byte{'T', 'N', 'B', 'U'}
	DefaultAuthKey = md5.Sum([]byte("ubnt"))
)

type Header struct {
	PacketVersion uint32
	MAC           string
	MACBytes      [6]byte
	Flags         uint16
	IV            [16]byte
	DataVersion   uint32
	PayloadLen    uint32
}

type Packet struct {
	Header         Header
	Payload        map[string]any
	UsedDefaultKey bool
	KeyKind        KeyKind
}

func FormatMAC(b [6]byte) string {
	return fmt.Sprintf("%02x:%02x:%02x:%02x:%02x:%02x", b[0], b[1], b[2], b[3], b[4], b[5])
}

func ParseMAC(s string) ([6]byte, error) {
	var out [6]byte
	clean := strings.ToLower(strings.NewReplacer(":", "", "-", "").Replace(s))
	b, err := hex.DecodeString(clean)
	if err != nil || len(b) != 6 {
		return out, fmt.Errorf("invalid mac: %q", s)
	}
	copy(out[:], b)
	return out, nil
}

func ParseHeader(raw []byte) (Header, error) {
	var h Header
	if len(raw) < HeaderSize {
		return h, fmt.Errorf("packet too short: %d", len(raw))
	}
	if !bytes.Equal(raw[0:4], Magic[:]) {
		return h, fmt.Errorf("invalid magic: %x", raw[0:4])
	}
	h.PacketVersion = binary.BigEndian.Uint32(raw[4:8])
	copy(h.MACBytes[:], raw[8:14])
	h.MAC = FormatMAC(h.MACBytes)
	h.Flags = binary.BigEndian.Uint16(raw[14:16])
	copy(h.IV[:], raw[16:32])
	h.DataVersion = binary.BigEndian.Uint32(raw[32:36])
	h.PayloadLen = binary.BigEndian.Uint32(raw[36:40])
	return h, nil
}

func decryptPayload(headerBytes, ciphertext []byte, flags uint16, iv [16]byte, key []byte) ([]byte, error) {
	if flags&FlagEncrypted == 0 {
		return ciphertext, nil
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	if flags&FlagAESGCM != 0 {
		gcm, err := cipher.NewGCMWithNonceSize(block, 16)
		if err != nil {
			return nil, err
		}
		return gcm.Open(nil, iv[:], ciphertext, headerBytes)
	}
	if len(ciphertext) == 0 || len(ciphertext)%aes.BlockSize != 0 {
		return nil, errors.New("invalid CBC ciphertext length")
	}
	plain := make([]byte, len(ciphertext))
	cipher.NewCBCDecrypter(block, iv[:]).CryptBlocks(plain, ciphertext)
	padLen := int(plain[len(plain)-1])
	if padLen <= 0 || padLen > aes.BlockSize || padLen > len(plain) {
		return nil, errors.New("invalid PKCS7 padding")
	}
	for i := len(plain) - padLen; i < len(plain); i++ {
		if int(plain[i]) != padLen {
			return nil, errors.New("invalid PKCS7 padding byte")
		}
	}
	return plain[:len(plain)-padLen], nil
}

// snappyDecompress is a pure-Go Snappy block decompressor (zero external dependencies).
func snappyDecompress(src []byte) ([]byte, error) {
	pos := 0
	n := len(src)
	var uncompLen uint64
	var shift uint
	for pos < n {
		b := src[pos]
		pos++
		uncompLen |= uint64(b&0x7f) << shift
		if b&0x80 == 0 {
			break
		}
		shift += 7
		if shift > 35 {
			return nil, errors.New("snappy varint overflow")
		}
	}
	if uncompLen > MaxDecodedBytes {
		return nil, errors.New("snappy payload too large")
	}
	out := make([]byte, 0, int(uncompLen))
	for pos < n {
		tag := src[pos]
		pos++
		switch tag & 0x03 {
		case 0: // Literal
			length := int(tag >> 2)
			if length < 60 {
				length++
			} else {
				extra := length - 59
				if pos+extra > n {
					return nil, errors.New("snappy truncated literal length")
				}
				length = 0
				for i := 0; i < extra; i++ {
					length |= int(src[pos+i]) << (8 * i)
				}
				length++
				pos += extra
			}
			if pos+length > n {
				return nil, errors.New("snappy truncated literal")
			}
			out = append(out, src[pos:pos+length]...)
			pos += length
		case 1: // Copy 1-byte offset
			if pos >= n {
				return nil, errors.New("snappy truncated copy1")
			}
			length := int((tag>>2)&0x07) + 4
			offset := (int(tag&0xe0) << 3) | int(src[pos])
			pos++
			if err := snappyCopy(&out, offset, length); err != nil {
				return nil, err
			}
		case 2: // Copy 2-byte offset
			if pos+2 > n {
				return nil, errors.New("snappy truncated copy2")
			}
			length := int(tag>>2) + 1
			offset := int(binary.LittleEndian.Uint16(src[pos : pos+2]))
			pos += 2
			if err := snappyCopy(&out, offset, length); err != nil {
				return nil, err
			}
		case 3: // Copy 4-byte offset
			if pos+4 > n {
				return nil, errors.New("snappy truncated copy4")
			}
			length := int(tag>>2) + 1
			offset := int(binary.LittleEndian.Uint32(src[pos : pos+4]))
			pos += 4
			if err := snappyCopy(&out, offset, length); err != nil {
				return nil, err
			}
		}
	}
	if uint64(len(out)) != uncompLen {
		return nil, fmt.Errorf("snappy length mismatch: got %d, want %d", len(out), uncompLen)
	}
	return out, nil
}

func snappyCopy(out *[]byte, offset, length int) error {
	if offset <= 0 || offset > len(*out) {
		return fmt.Errorf("snappy invalid offset %d", offset)
	}
	if len(*out)+length > MaxDecodedBytes {
		return errors.New("snappy output exceeds limit")
	}
	for i := 0; i < length; i++ {
		*out = append(*out, (*out)[len(*out)-offset])
	}
	return nil
}

func Decode(raw []byte, authKey []byte) (*Packet, error) {
	return DecodeWithKeys(raw, authKey, nil)
}

func DecodeWithKeys(raw []byte, confirmedKey, pendingKey []byte) (*Packet, error) {
	h, err := ParseHeader(raw)
	if err != nil {
		return nil, err
	}
	if h.Flags&FlagEncrypted == 0 {
		return nil, errors.New("unencrypted inform rejected")
	}
	if h.Flags&FlagZlib != 0 && h.Flags&FlagSnappy != 0 {
		return nil, errors.New("invalid flags: both zlib and snappy set")
	}
	if h.DataVersion != 1 {
		return nil, fmt.Errorf("unsupported data version: %d", h.DataVersion)
	}
	if uint64(h.PayloadLen) > uint64(len(raw)-HeaderSize) {
		return nil, fmt.Errorf("truncated payload: have %d, need %d", len(raw)-HeaderSize, h.PayloadLen)
	}
	end := HeaderSize + int(h.PayloadLen)
	headerBytes := raw[:HeaderSize]
	ciphertext := raw[HeaderSize:end]

	type keyAttempt struct {
		key  []byte
		kind KeyKind
	}
	var attempts []keyAttempt
	if len(pendingKey) == 16 {
		attempts = append(attempts, keyAttempt{key: pendingKey, kind: KeyKindPending})
	}
	if len(confirmedKey) == 16 {
		attempts = append(attempts, keyAttempt{key: confirmedKey, kind: KeyKindConfirmed})
	}
	attempts = append(attempts, keyAttempt{key: DefaultAuthKey[:], kind: KeyKindDefault})

	var plain []byte
	var matchedKind KeyKind
	var lastErr error
	for _, a := range attempts {
		plain, lastErr = decryptPayload(headerBytes, ciphertext, h.Flags, h.IV, a.key)
		if lastErr == nil {
			matchedKind = a.kind
			break
		}
	}
	if lastErr != nil {
		return nil, fmt.Errorf("decrypt failed for %s: %w", h.MAC, lastErr)
	}

	if h.Flags&FlagZlib != 0 {
		zr, err := zlib.NewReader(bytes.NewReader(plain))
		if err != nil {
			return nil, err
		}
		limited := io.LimitReader(zr, MaxDecodedBytes+1)
		plain, err = io.ReadAll(limited)
		_ = zr.Close()
		if err != nil {
			return nil, err
		}
		if len(plain) > MaxDecodedBytes {
			return nil, errors.New("zlib payload too large")
		}
	} else if h.Flags&FlagSnappy != 0 {
		plain, err = snappyDecompress(plain)
		if err != nil {
			return nil, err
		}
	}

	var payload map[string]any
	if err := json.Unmarshal(plain, &payload); err != nil {
		return nil, err
	}
	return &Packet{
		Header:         h,
		Payload:        payload,
		UsedDefaultKey: matchedKind == KeyKindDefault,
		KeyKind:        matchedKind,
	}, nil
}

func Encode(mac string, payload map[string]any, authKey []byte, useGCM bool, useZlib bool) ([]byte, error) {
	return EncodeWithVersion(mac, 0, payload, authKey, useGCM, useZlib)
}

func EncodeWithVersion(mac string, packetVersion uint32, payload map[string]any, authKey []byte, useGCM bool, useZlib bool) ([]byte, error) {
	macBytes, err := ParseMAC(mac)
	if err != nil {
		return nil, err
	}
	rawJSON, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	flags := uint16(FlagEncrypted)
	body := rawJSON
	if useZlib {
		flags |= FlagZlib
		var buf bytes.Buffer
		zw := zlib.NewWriter(&buf)
		if _, err := zw.Write(rawJSON); err != nil {
			return nil, err
		}
		if err := zw.Close(); err != nil {
			return nil, err
		}
		body = buf.Bytes()
	}
	if useGCM {
		flags |= FlagAESGCM
	}

	var iv [16]byte
	if _, err := io.ReadFull(rand.Reader, iv[:]); err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(authKey)
	if err != nil {
		return nil, err
	}

	header := make([]byte, HeaderSize)
	copy(header[0:4], Magic[:])
	binary.BigEndian.PutUint32(header[4:8], packetVersion)
	copy(header[8:14], macBytes[:])
	binary.BigEndian.PutUint16(header[14:16], flags)
	copy(header[16:32], iv[:])
	binary.BigEndian.PutUint32(header[32:36], 1)

	if useGCM {
		gcm, err := cipher.NewGCMWithNonceSize(block, 16)
		if err != nil {
			return nil, err
		}
		payloadLen := uint32(len(body) + gcm.Overhead())
		binary.BigEndian.PutUint32(header[36:40], payloadLen)
		ct := gcm.Seal(nil, iv[:], body, header)
		return append(header, ct...), nil
	}

	padLen := aes.BlockSize - (len(body) % aes.BlockSize)
	padded := append(append([]byte(nil), body...), bytes.Repeat([]byte{byte(padLen)}, padLen)...)
	ct := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, iv[:]).CryptBlocks(ct, padded)
	binary.BigEndian.PutUint32(header[36:40], uint32(len(ct)))
	return append(header, ct...), nil
}
