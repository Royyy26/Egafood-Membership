package opaque

import (
	"bytes"
	"testing"
)

func TestRoundTripAndTamper(t *testing.T) {
	c, _ := New(bytes.Repeat([]byte{1}, 32), "audit")
	s := c.Encode(42)
	if id, err := c.Decode(s); err != nil || id != 42 {
		t.Fatalf("decode: %d %v", id, err)
	}
	other, _ := New(bytes.Repeat([]byte{1}, 32), "lain")
	if _, err := other.Decode(s); err == nil {
		t.Error("label berbeda harus ditolak")
	}
	if _, err := c.Decode("abc"); err == nil {
		t.Error("string rusak harus ditolak")
	}
}
