package base64

import (
	"bytes"
	"testing"
)

func TestEncodeAndDecode(t *testing.T) {
	t.Parallel()

	if got, want := EncodeString("Hello, World!"), "SGVsbG8sIFdvcmxkIQ=="; got != want {
		t.Fatalf("EncodeString() = %q, want %q", got, want)
	}
	if got := EncodeString(""); got != "" {
		t.Fatalf("EncodeString(\"\") = %q, want empty", got)
	}

	got, err := DecodeToString("  SGVsbG8sIFdvcmxkIQ==\n")
	if err != nil {
		t.Fatalf("DecodeToString() error = %v", err)
	}
	if got != "Hello, World!" {
		t.Fatalf("DecodeToString() = %q, want %q", got, "Hello, World!")
	}

	raw := []byte{0x00, 0x01, 0xFF, 0xFE}
	decoded, err := Decode(Encode(raw))
	if err != nil {
		t.Fatalf("Decode(Encode(raw)) error = %v", err)
	}
	if !bytes.Equal(decoded, raw) {
		t.Fatalf("round-trip = %x, want %x", decoded, raw)
	}
}

func TestDecodeInvalid(t *testing.T) {
	t.Parallel()

	for _, input := range []string{"SGVsbG8gV29ybGQ!invalid", "SGVsbG8===", "SGVsbG8"} {
		if _, err := Decode(input); err == nil {
			t.Errorf("Decode(%q) expected error, got nil", input)
		}
		if _, err := DecodeToString(input); err == nil {
			t.Errorf("DecodeToString(%q) expected error, got nil", input)
		}
	}
}
