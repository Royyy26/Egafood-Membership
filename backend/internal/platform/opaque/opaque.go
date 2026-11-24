// Package opaque menyamarkan ID internal BIGINT menjadi string yang stabil dan tidak bisa ditebak, untuk
// tabel yang tidak punya public_id (mis. audit_logs). ID internal tidak pernah keluar mentah (dokumen 19 §2).
package opaque

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"errors"

	"github.com/google/uuid"
)

// Codec mengenkripsi satu blok AES: 8 byte ID + 8 byte nol sebagai pemeriksa keaslian.
type Codec struct{ blk cipher.Block }

// New menurunkan kunci khusus dari kunci induk dan label, agar tiap jenis ID punya ruang sendiri.
func New(master []byte, label string) (*Codec, error) {
	m := hmac.New(sha256.New, master)
	m.Write([]byte("opaque-id:" + label))
	blk, err := aes.NewCipher(m.Sum(nil))
	if err != nil {
		return nil, err
	}
	return &Codec{blk: blk}, nil
}

func (c *Codec) Encode(id int64) string {
	var b [16]byte
	binary.BigEndian.PutUint64(b[:8], uint64(id))
	c.blk.Encrypt(b[:], b[:])
	return base64.RawURLEncoding.EncodeToString(b[:])
}

var ErrInvalid = errors.New("id tidak valid")

func (c *Codec) Decode(s string) (int64, error) {
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil || len(raw) != 16 {
		return 0, ErrInvalid
	}
	c.blk.Decrypt(raw, raw)
	for _, x := range raw[8:] {
		if x != 0 {
			return 0, ErrInvalid
		}
	}
	return int64(binary.BigEndian.Uint64(raw[:8])), nil
}

// UUID menulis ID samaran dalam bentuk UUID, untuk kolom kontrak berformat uuid (mis. SyncRun.id).
// Bentuknya tidak mengikuti versi UUID mana pun; klien memperlakukannya sebagai string buram.
func (c *Codec) UUID(id int64) uuid.UUID {
	var b [16]byte
	binary.BigEndian.PutUint64(b[:8], uint64(id))
	c.blk.Encrypt(b[:], b[:])
	return uuid.UUID(b)
}

func (c *Codec) FromUUID(u uuid.UUID) (int64, error) {
	b := [16]byte(u)
	c.blk.Decrypt(b[:], b[:])
	for _, x := range b[8:] {
		if x != 0 {
			return 0, ErrInvalid
		}
	}
	return int64(binary.BigEndian.Uint64(b[:8])), nil
}
