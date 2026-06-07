package encoding

import (
	"os"
	"testing"
)

func TestDecode_NoBOM_UTF8(t *testing.T) {
	in := []byte("hello world")
	text, bom := Decode(in)
	if text != "hello world" {
		t.Errorf("expected 'hello world', got %q", text)
	}
	if bom != NoBOM {
		t.Errorf("expected NoBOM, got %v", bom)
	}
}

func TestDecode_UTF8BOM(t *testing.T) {
	in := []byte{0xEF, 0xBB, 0xBF, 'h', 'e', 'l', 'l', 'o'}
	text, bom := Decode(in)
	if text != "hello" {
		t.Errorf("expected 'hello', got %q", text)
	}
	if bom != UTF8BOM {
		t.Errorf("expected UTF8BOM, got %v", bom)
	}
}

func TestDecode_UTF16LE(t *testing.T) {
	// "hi" in UTF-16LE: h=0x0068 i=0x0069
	in := []byte{0xFF, 0xFE, 0x68, 0x00, 0x69, 0x00}
	text, bom := Decode(in)
	if text != "hi" {
		t.Errorf("expected 'hi', got %q", text)
	}
	if bom != UTF16LE {
		t.Errorf("expected UTF16LE, got %v", bom)
	}
}

func TestDecode_UTF16BE(t *testing.T) {
	// "hi" in UTF-16BE: h=0x0068 i=0x0069
	in := []byte{0xFE, 0xFF, 0x00, 0x68, 0x00, 0x69}
	text, bom := Decode(in)
	if text != "hi" {
		t.Errorf("expected 'hi', got %q", text)
	}
	if bom != UTF16BE {
		t.Errorf("expected UTF16BE, got %v", bom)
	}
}

func TestDecode_ChineseContent(t *testing.T) {
	// UTF-8 encoded Chinese without BOM
	in := []byte("你好世界 hello")
	text, bom := Decode(in)
	if text != "你好世界 hello" {
		t.Errorf("expected '你好世界 hello', got %q", text)
	}
	if bom != NoBOM {
		t.Errorf("expected NoBOM, got %v", bom)
	}
}

func TestDecode_ChineseUTF8BOM(t *testing.T) {
	in := append([]byte{0xEF, 0xBB, 0xBF}, []byte("中文 mixed English")...)
	text, bom := Decode(in)
	if text != "中文 mixed English" {
		t.Errorf("expected '中文 mixed English', got %q", text)
	}
	if bom != UTF8BOM {
		t.Errorf("expected UTF8BOM, got %v", bom)
	}
}

func TestDecode_Empty(t *testing.T) {
	text, bom := Decode([]byte{})
	if text != "" {
		t.Errorf("expected empty string, got %q", text)
	}
	if bom != NoBOM {
		t.Errorf("expected NoBOM, got %v", bom)
	}
}

func TestEncode_NoBOM(t *testing.T) {
	out := Encode("hello", false, NoBOM)
	if string(out) != "hello" {
		t.Errorf("expected 'hello', got %q", string(out))
	}
}

func TestEncode_UTF8BOM(t *testing.T) {
	out := Encode("hello", true, UTF8BOM)
	if len(out) != 8 || out[0] != 0xEF || out[1] != 0xBB || out[2] != 0xBF {
		t.Errorf("expected UTF-8 BOM prefix, got %v", out[:min(3, len(out))])
	}
	if string(out[3:]) != "hello" {
		t.Errorf("expected 'hello' after BOM, got %q", string(out[3:]))
	}
}

func TestEncode_KeepBOMFalse_IgnoresBOM(t *testing.T) {
	out := Encode("hello", false, UTF8BOM)
	if string(out) != "hello" {
		t.Errorf("expected 'hello' without BOM, got %q", string(out))
	}
}

func TestRoundTrip_UTF8(t *testing.T) {
	orig := "Hello 世界 🌍"
	enc := Encode(orig, false, NoBOM)
	dec, bom := Decode(enc)
	if dec != orig {
		t.Errorf("round-trip failed: got %q, want %q", dec, orig)
	}
	if bom != NoBOM {
		t.Errorf("expected NoBOM, got %v", bom)
	}
}

func TestRoundTrip_UTF8BOM(t *testing.T) {
	orig := []byte("mixed 中文 content")
	dec, detectedBOM := Decode(orig)
	enc := Encode(dec, false, detectedBOM)
	dec2, bom2 := Decode(enc)
	if dec2 != dec {
		t.Errorf("re-encode round-trip failed: %q vs %q", dec2, dec)
	}
	if bom2 != NoBOM {
		t.Errorf("expected NoBOM after re-encode, got %v", bom2)
	}
}

func TestRoundTrip_UTF16LE(t *testing.T) {
	orig := "Hello 世界"
	enc := Encode(orig, true, UTF16LE)
	dec, bom := Decode(enc)
	if dec != orig {
		t.Errorf("UTF-16LE round-trip failed: got %q, want %q", dec, orig)
	}
	if bom != UTF16LE {
		t.Errorf("expected UTF16LE BOM, got %v", bom)
	}
}

func TestRoundTrip_FileWrite(t *testing.T) {
	orig := "Test file content 测试\nline2"
	f, err := os.CreateTemp("", "enc-test-*.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(f.Name())

	if _, err := f.Write(Encode(orig, false, NoBOM)); err != nil {
		t.Fatal(err)
	}
	f.Close()

	data, err := os.ReadFile(f.Name())
	if err != nil {
		t.Fatal(err)
	}
	dec, bom := Decode(data)
	if dec != orig {
		t.Errorf("file round-trip failed: got %q, want %q", dec, orig)
	}
	if bom != NoBOM {
		t.Errorf("expected NoBOM, got %v", bom)
	}
}
