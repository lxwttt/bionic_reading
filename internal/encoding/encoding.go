// Package encoding handles UTF BOM detection and cross-platform decode/encode.
// Only UTF-8 and UTF-16 are supported (zero external dependencies).
package encoding

import (
	"encoding/binary"
	"unicode/utf16"
	"unicode/utf8"
)

// BOM indicates the detected byte-order mark, if any.
type BOM int

const (
	NoBOM    BOM = iota // no BOM present; assumed UTF-8
	UTF8BOM             // EF BB BF
	UTF16LE             // FF FE
	UTF16BE             // FE FF
)

// String returns a human-readable BOM description.
func (b BOM) String() string {
	switch b {
	case UTF8BOM:
		return "UTF-8-BOM"
	case UTF16LE:
		return "UTF-16LE"
	case UTF16BE:
		return "UTF-16BE"
	default:
		return "none"
	}
}

// Decode detects and strips BOM, returning the content as a UTF-8 Go string
// together with the BOM type that was found.
func Decode(b []byte) (text string, bom BOM) {
	if len(b) >= 3 && b[0] == 0xEF && b[1] == 0xBB && b[2] == 0xBF {
		return string(b[3:]), UTF8BOM
	}
	if len(b) >= 2 && b[0] == 0xFF && b[1] == 0xFE {
		return utf16BytesToUTF8(b[2:], binary.LittleEndian), UTF16LE
	}
	if len(b) >= 2 && b[0] == 0xFE && b[1] == 0xFF {
		return utf16BytesToUTF8(b[2:], binary.BigEndian), UTF16BE
	}
	return string(b), NoBOM
}

// Encode converts a UTF-8 Go string to []byte, optionally prepending a BOM.
func Encode(text string, keepBOM bool, bom BOM) []byte {
	if !keepBOM {
		return []byte(text)
	}
	switch bom {
	case UTF8BOM:
		out := make([]byte, 3+len(text))
		out[0], out[1], out[2] = 0xEF, 0xBB, 0xBF
		copy(out[3:], text)
		return out
	case UTF16LE:
		return utf8ToUTF16Bytes(text, binary.LittleEndian)
	case UTF16BE:
		return utf8ToUTF16Bytes(text, binary.BigEndian)
	default:
		return []byte(text)
	}
}

func utf16BytesToUTF8(b []byte, order binary.ByteOrder) string {
	if len(b)%2 != 0 {
		b = b[:len(b)-1] // truncate odd trailing byte
	}
	u16 := make([]uint16, len(b)/2)
	for i := range u16 {
		u16[i] = order.Uint16(b[i*2:])
	}
	runes := utf16.Decode(u16)
	buf := make([]byte, 0, len(b))
	for _, r := range runes {
		var tmp [utf8.UTFMax]byte
		n := utf8.EncodeRune(tmp[:], r)
		buf = append(buf, tmp[:n]...)
	}
	return string(buf)
}

func utf8ToUTF16Bytes(text string, order binary.ByteOrder) []byte {
	runes := []rune(text)
	u16 := utf16.Encode(runes)
	out := make([]byte, len(u16)*2+2)
	if order == binary.LittleEndian {
		out[0], out[1] = 0xFF, 0xFE
	} else {
		out[0], out[1] = 0xFE, 0xFF
	}
	for i, v := range u16 {
		order.PutUint16(out[2+i*2:], v)
	}
	return out
}
