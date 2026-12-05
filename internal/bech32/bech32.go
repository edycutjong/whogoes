// Package bech32 decodes and encodes BIP-173 bech32 strings, enough to tell a
// real gno address literal ("g1…", 20-byte payload, valid checksum) from any
// other string, and to mint deterministic bystander addresses.
package bech32

import (
	"crypto/sha256"
	"errors"
	"strings"
)

const charset = "qpzry9x8gf2tvdw0s3jn54khce6mua7l"

var gen = [5]uint32{0x3b6a57b2, 0x26508e6d, 0x1ea119fa, 0x3d4233dd, 0x2a1462b3}

func polymod(values []byte) uint32 {
	chk := uint32(1)
	for _, v := range values {
		top := chk >> 25
		chk = (chk&0x1ffffff)<<5 ^ uint32(v)
		for i := 0; i < 5; i++ {
			if (top>>uint(i))&1 == 1 {
				chk ^= gen[i]
			}
		}
	}
	return chk
}

func hrpExpand(hrp string) []byte {
	out := make([]byte, 0, len(hrp)*2+1)
	for i := 0; i < len(hrp); i++ {
		out = append(out, hrp[i]>>5)
	}
	out = append(out, 0)
	for i := 0; i < len(hrp); i++ {
		out = append(out, hrp[i]&31)
	}
	return out
}

// Decode returns the human-readable part and the 8-bit payload of s.
func Decode(s string) (string, []byte, error) {
	if len(s) < 8 || len(s) > 90 {
		return "", nil, errors.New("bech32: bad length")
	}
	if strings.ToLower(s) != s {
		return "", nil, errors.New("bech32: not lowercase")
	}
	pos := strings.LastIndexByte(s, '1')
	if pos < 1 || pos+7 > len(s) {
		return "", nil, errors.New("bech32: bad separator")
	}
	hrp := s[:pos]
	data := make([]byte, 0, len(s)-pos-1)
	for i := pos + 1; i < len(s); i++ {
		d := strings.IndexByte(charset, s[i])
		if d < 0 {
			return "", nil, errors.New("bech32: bad character")
		}
		data = append(data, byte(d))
	}
	if polymod(append(hrpExpand(hrp), data...)) != 1 {
		return "", nil, errors.New("bech32: bad checksum")
	}
	payload, err := convert(data[:len(data)-6], 5, 8, false)
	return hrp, payload, err
}

// Encode returns the bech32 string for hrp and an 8-bit payload.
func Encode(hrp string, payload []byte) (string, error) {
	data, err := convert(payload, 8, 5, true)
	if err != nil {
		return "", err
	}
	values := append(hrpExpand(hrp), data...)
	mod := polymod(append(values, 0, 0, 0, 0, 0, 0)) ^ 1
	var b strings.Builder
	b.WriteString(hrp)
	b.WriteByte('1')
	for _, d := range data {
		b.WriteByte(charset[d])
	}
	for i := 0; i < 6; i++ {
		b.WriteByte(charset[(mod>>uint(5*(5-i)))&31])
	}
	return b.String(), nil
}

func convert(data []byte, from, to uint, pad bool) ([]byte, error) {
	acc, bits := uint32(0), uint(0)
	maxv := uint32(1)<<to - 1
	var out []byte
	for _, v := range data {
		if uint32(v)>>from != 0 {
			return nil, errors.New("bech32: bad data")
		}
		acc = acc<<from | uint32(v)
		bits += from
		for bits >= to {
			bits -= to
			out = append(out, byte(acc>>bits&maxv))
		}
	}
	if pad {
		if bits > 0 {
			out = append(out, byte(acc<<(to-bits)&maxv))
		}
	} else if bits >= from || acc<<(to-bits)&maxv != 0 {
		return nil, errors.New("bech32: bad padding")
	}
	return out, nil
}

// IsAddress reports whether s is a whole, checksum-valid gno account address.
func IsAddress(s string) bool {
	hrp, payload, err := Decode(s)
	return err == nil && hrp == "g" && len(payload) == 20
}

// RealmAddress is the address the chain derives for a package path
// (gnovm DerivePkgCryptoAddr at the Onyx commit): a MsgRun path
// gno.land/e/<addr>/run is that address; any other path is the first 20 bytes
// of SHA-256("pkgPath:" + path).
func RealmAddress(pkgpath string) string {
	if strings.HasPrefix(pkgpath, "gno.land/e/") {
		if parts := strings.Split(pkgpath, "/"); len(parts) >= 3 && IsAddress(parts[2]) {
			return parts[2]
		}
	}
	h := sha256.Sum256([]byte("pkgPath:" + pkgpath))
	a, _ := Encode("g", h[:20])
	return a
}
