package crypto

import (
	"bytes"
	"testing"
)

func TestPasswordRoundTrip(t *testing.T) {
	h, err := HashPassword("kata sandi panjang 123")
	if err != nil {
		t.Fatal(err)
	}
	if !VerifyPassword("kata sandi panjang 123", h) {
		t.Error("kata sandi benar ditolak")
	}
	if VerifyPassword("kata sandi panjang 124", h) {
		t.Error("kata sandi salah diterima")
	}
	if VerifyPassword("x", "bukan-hash") {
		t.Error("hash rusak diterima")
	}
}

func TestSealerBindsAAD(t *testing.T) {
	s, err := NewSealer(bytes.Repeat([]byte{7}, 32))
	if err != nil {
		t.Fatal(err)
	}
	c, _ := s.Seal([]byte("rahasia"), []byte("totp:a"))
	if p, err := s.Open(c, []byte("totp:a")); err != nil || string(p) != "rahasia" {
		t.Fatalf("buka gagal: %v", err)
	}
	if _, err := s.Open(c, []byte("totp:b")); err == nil {
		t.Error("ciphertext untuk admin lain harus ditolak")
	}
	if _, err := NewSealer([]byte("pendek")); err == nil {
		t.Error("kunci pendek harus ditolak")
	}
}
