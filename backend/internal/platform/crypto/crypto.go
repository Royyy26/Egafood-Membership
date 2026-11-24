// Package crypto: hash kata sandi Argon2id (dokumen 17 §8.1), enkripsi AES-256-GCM untuk rahasia
// yang disimpan (rahasia TOTP; token Accurate di tahap I-2), dan token acak.
package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// Parameter Argon2id mengikuti rekomendasi minimum OWASP (19 MiB, 2 iterasi, 1 paralel).
const (
	argonMemory  = 19 * 1024
	argonTime    = 2
	argonThreads = 1
	argonKeyLen  = 32
	argonSaltLen = 16
)

// HashPassword menghasilkan string PHC: $argon2id$v=19$m=…,t=…,p=…$salt$hash
func HashPassword(pw string) (string, error) {
	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	h := argon2.IDKey([]byte(pw), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, argonMemory, argonTime, argonThreads,
		b64(salt), b64(h)), nil
}

// VerifyPassword membandingkan dalam waktu konstan. Parameter dibaca dari hash (bisa dinaikkan nanti).
func VerifyPassword(pw, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false
	}
	var m, t uint32
	var p uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &m, &t, &p); err != nil {
		return false
	}
	salt, err1 := base64.RawStdEncoding.DecodeString(parts[4])
	want, err2 := base64.RawStdEncoding.DecodeString(parts[5])
	if err1 != nil || err2 != nil || len(want) == 0 {
		return false
	}
	got := argon2.IDKey([]byte(pw), salt, t, m, p, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1
}

// dummyHash dipakai saat email tidak ditemukan agar waktu respons sama (tidak membocorkan email terdaftar).
var dummyHash, _ = HashPassword("tidak-dipakai-untuk-apa-pun")

func BurnPasswordCheck(pw string) { VerifyPassword(pw, dummyHash) }

func b64(b []byte) string { return base64.RawStdEncoding.EncodeToString(b) }

// Sealer mengenkripsi data kecil dengan AES-256-GCM. Format: 0x01 | nonce(12) | ciphertext.
// Kunci dari konfigurasi (DATA_ENCRYPTION_KEY); envelope encryption dengan KMS menyusul saat hosting
// diputuskan (OBD-40), tanpa mengubah pemanggil.
type Sealer struct{ aead cipher.AEAD }

func NewSealer(key []byte) (*Sealer, error) {
	if len(key) != 32 {
		return nil, errors.New("kunci enkripsi harus 32 byte")
	}
	blk, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	a, err := cipher.NewGCM(blk)
	if err != nil {
		return nil, err
	}
	return &Sealer{aead: a}, nil
}

// Seal mengenkripsi plaintext; aad mengikat ciphertext ke konteksnya (mis. "totp:<admin uuid>").
func (s *Sealer) Seal(plain, aad []byte) ([]byte, error) {
	nonce := make([]byte, s.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	out := append([]byte{1}, nonce...)
	return s.aead.Seal(out, nonce, plain, aad), nil
}

func (s *Sealer) Open(sealed, aad []byte) ([]byte, error) {
	ns := s.aead.NonceSize()
	if len(sealed) < 1+ns || sealed[0] != 1 {
		return nil, errors.New("format data terenkripsi tidak dikenal")
	}
	return s.aead.Open(nil, sealed[1:1+ns], sealed[1+ns:], aad)
}

// RandomToken mengembalikan token acak base64url (n byte entropi).
func RandomToken(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// TokenHash adalah SHA-256 token; hanya hash yang disimpan di database.
func TokenHash(token string) []byte {
	h := sha256.Sum256([]byte(token))
	return h[:]
}
