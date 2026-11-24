package totp

import (
	"strings"
	"testing"
	"time"
)

// Vektor uji RFC 6238 Lampiran B (SHA1, rahasia "12345678901234567890"), 6 digit terakhir.
func TestRFC6238Vectors(t *testing.T) {
	secret := []byte("12345678901234567890")
	cases := map[int64]string{59: "287082", 1111111109: "081804", 1111111111: "050471", 1234567890: "005924", 2000000000: "279037"}
	for ts, want := range cases {
		if got := Code(secret, ts/30); got != want {
			t.Errorf("T=%d: dapat %s, harap %s", ts, got, want)
		}
	}
}

func TestVerifySkewAndReject(t *testing.T) {
	secret := []byte("12345678901234567890")
	now := time.Unix(1111111111, 0)
	if _, ok := Verify(secret, Code(secret, now.Unix()/30-1), now); !ok {
		t.Error("kode satu langkah sebelumnya harus diterima")
	}
	if _, ok := Verify(secret, Code(secret, now.Unix()/30-2), now); ok {
		t.Error("kode dua langkah sebelumnya harus ditolak")
	}
	if _, ok := Verify(secret, "12345", now); ok {
		t.Error("kode 5 digit harus ditolak")
	}
}

func TestURI(t *testing.T) {
	u := URI([]byte("12345678901234567890"), "Membership Uji", "a@b.local")
	if !strings.HasPrefix(u, "otpauth://totp/Membership%20Uji:a@b.local?") || !strings.Contains(u, "secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ") {
		t.Errorf("URI tidak sesuai: %s", u)
	}
}
