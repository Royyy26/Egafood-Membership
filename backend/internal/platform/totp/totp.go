// Package totp: kode sekali pakai berbasis waktu (RFC 6238, HMAC-SHA1, 6 digit, 30 detik), kompatibel dengan
// aplikasi authenticator umum.
package totp

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"net/url"
	"strings"
	"time"
)

const (
	period = 30
	digits = 6
	skew   = 1 // terima satu langkah sebelum dan sesudah (jam ponsel sedikit meleset)
)

var enc = base32.StdEncoding.WithPadding(base32.NoPadding)

// NewSecret membuat rahasia 20 byte (160 bit, panjang yang disarankan RFC 4226).
func NewSecret() ([]byte, error) {
	b := make([]byte, 20)
	_, err := rand.Read(b)
	return b, err
}

// URI untuk kode QR di aplikasi authenticator.
func URI(secret []byte, issuer, account string) string {
	label := url.PathEscape(issuer) + ":" + url.PathEscape(account)
	q := url.Values{}
	q.Set("secret", enc.EncodeToString(secret))
	q.Set("issuer", issuer)
	q.Set("algorithm", "SHA1")
	q.Set("digits", fmt.Sprint(digits))
	q.Set("period", fmt.Sprint(period))
	return "otpauth://totp/" + label + "?" + q.Encode()
}

// Code menghitung kode untuk langkah waktu tertentu.
func Code(secret []byte, step int64) string {
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], uint64(step))
	m := hmac.New(sha1.New, secret)
	m.Write(msg[:])
	sum := m.Sum(nil)
	off := sum[len(sum)-1] & 0x0f
	v := binary.BigEndian.Uint32(sum[off:off+4]) & 0x7fffffff
	return fmt.Sprintf("%0*d", digits, v%1_000_000)
}

// Verify mengembalikan langkah waktu yang cocok (untuk mencegah kode dipakai dua kali) dan ok.
func Verify(secret []byte, code string, now time.Time) (int64, bool) {
	code = strings.TrimSpace(code)
	if len(code) != digits {
		return 0, false
	}
	cur := now.Unix() / period
	for d := int64(-skew); d <= skew; d++ {
		if subtle.ConstantTimeCompare([]byte(Code(secret, cur+d)), []byte(code)) == 1 {
			return cur + d, true
		}
	}
	return 0, false
}
