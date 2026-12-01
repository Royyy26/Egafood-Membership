// Package blob: penyimpanan bukti foto privat (I4-4, dokumen 34). Implementasi disk untuk dev/staging; file berada
// di folder di luar folder yang disajikan dan hanya bisa diakses lewat URL bertanda tangan HMAC berumur pendek.
// Penyimpanan objek (S3-compatible) menggantikan implementasi ini setelah OBD-40 tanpa mengubah pemanggil.
package blob

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"egafood-membership/backend/internal/platform/httpx"
)

// Store: kemampuan yang dipakai modul mapping.
type Store interface {
	// SignPut: URL unggah sekali untuk key dengan tipe dan ukuran tepat.
	SignPut(key, contentType string, size int64, ttl time.Duration) (string, time.Time)
	// SignGet: URL lihat berumur pendek.
	SignGet(key, contentType string, ttl time.Duration) (string, time.Time)
	Exists(key string) (bool, error)
	Delete(key string) error
}

// Disk menyimpan file di dir; URL bertanda tangan dilayani Handler di baseURL.
type Disk struct {
	dir     string
	baseURL string
	key     []byte
	now     func() time.Time
}

func NewDisk(dir, baseURL string, master []byte) (*Disk, error) {
	if dir == "" {
		return nil, errors.New("BLOB_DIR belum diisi")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	m := hmac.New(sha256.New, master)
	m.Write([]byte("blob-url"))
	return &Disk{dir: dir, baseURL: strings.TrimRight(baseURL, "/"), key: m.Sum(nil), now: time.Now}, nil
}

// SetClock dipakai uji.
func (d *Disk) SetClock(now func() time.Time) { d.now = now }

var keyPattern = regexp.MustCompile(`^[a-z0-9-]{1,40}/[a-f0-9]{32}$`)

func (d *Disk) sig(method, key, ct string, size, exp int64) string {
	m := hmac.New(sha256.New, d.key)
	m.Write([]byte(method + "\n" + key + "\n" + ct + "\n" + strconv.FormatInt(size, 10) + "\n" + strconv.FormatInt(exp, 10)))
	return hex.EncodeToString(m.Sum(nil))
}

func (d *Disk) sign(method, key, ct string, size int64, ttl time.Duration) (string, time.Time) {
	exp := d.now().Add(ttl).Truncate(time.Second)
	q := url.Values{"ct": {ct}, "exp": {strconv.FormatInt(exp.Unix(), 10)}}
	if method == http.MethodPut {
		q.Set("n", strconv.FormatInt(size, 10))
	}
	q.Set("sig", d.sig(method, key, ct, size, exp.Unix()))
	return d.baseURL + "/" + key + "?" + q.Encode(), exp.UTC()
}

func (d *Disk) SignPut(key, ct string, size int64, ttl time.Duration) (string, time.Time) {
	return d.sign(http.MethodPut, key, ct, size, ttl)
}

func (d *Disk) SignGet(key, ct string, ttl time.Duration) (string, time.Time) {
	return d.sign(http.MethodGet, key, ct, 0, ttl)
}

func (d *Disk) path(key string) (string, error) {
	if !keyPattern.MatchString(key) {
		return "", errors.New("key tidak sah")
	}
	return filepath.Join(d.dir, filepath.FromSlash(key)), nil
}

func (d *Disk) Exists(key string) (bool, error) {
	p, err := d.path(key)
	if err != nil {
		return false, err
	}
	_, err = os.Stat(p)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

func (d *Disk) Delete(key string) error {
	p, err := d.path(key)
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// Write menyimpan berkas yang sudah diperiksa pemanggil (gambar reward, I-5b). Berkas yang sudah ada tidak ditimpa.
func (d *Disk) Write(key string, data []byte) error {
	p, err := d.path(key)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		_ = os.Remove(p)
		return err
	}
	return f.Close()
}

// Open membuka berkas untuk disajikan langsung oleh API (gambar reward).
func (d *Disk) Open(key string) (io.ReadSeekCloser, error) {
	p, err := d.path(key)
	if err != nil {
		return nil, err
	}
	return os.Open(p)
}

// Handler melayani GET dan PUT /{prefix}/{name} dengan tanda tangan. Respons gagal sengaja seragam (404).
func (d *Disk) Handler(r chi.Router) {
	r.Get("/{prefix}/{name}", httpx.Wrap(d.serveGet))
	r.Put("/{prefix}/{name}", httpx.Wrap(d.servePut))
}

func (d *Disk) check(r *http.Request, method string) (string, string, int64, error) {
	key := chi.URLParam(r, "prefix") + "/" + chi.URLParam(r, "name")
	q := r.URL.Query()
	ct := q.Get("ct")
	exp, err1 := strconv.ParseInt(q.Get("exp"), 10, 64)
	var size int64
	var err2 error
	if method == http.MethodPut {
		size, err2 = strconv.ParseInt(q.Get("n"), 10, 64)
	}
	if err1 != nil || err2 != nil || !keyPattern.MatchString(key) || exp < d.now().Unix() ||
		!hmac.Equal([]byte(q.Get("sig")), []byte(d.sig(method, key, ct, size, exp))) {
		return "", "", 0, httpx.ErrNotFound()
	}
	return key, ct, size, nil
}

func (d *Disk) serveGet(w http.ResponseWriter, r *http.Request) error {
	key, ct, _, err := d.check(r, http.MethodGet)
	if err != nil {
		return err
	}
	p, _ := d.path(key)
	f, err := os.Open(p)
	if err != nil {
		return httpx.ErrNotFound()
	}
	defer f.Close()
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Disposition", "inline")
	_, _ = io.Copy(w, f)
	return nil
}

// servePut: ukuran dan tipe harus sama dengan yang ditandatangani, dan isi file harus benar-benar gambar jenis itu.
// File yang sudah ada tidak ditimpa (URL unggah sekali pakai).
func (d *Disk) servePut(w http.ResponseWriter, r *http.Request) error {
	key, ct, size, err := d.check(r, http.MethodPut)
	if err != nil {
		return err
	}
	if r.Header.Get("Content-Type") != ct {
		return httpx.Fields{"Content-Type": "MISMATCH"}.Err()
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, size+1))
	if err != nil {
		return err
	}
	if int64(len(body)) != size {
		return httpx.Fields{"body": "SIZE_MISMATCH"}.Err()
	}
	if http.DetectContentType(body) != ct {
		return httpx.Fields{"body": "NOT_AN_IMAGE"}.Err()
	}
	p, _ := d.path(key)
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, os.ErrExist) {
		return httpx.ErrConflict("sudah diunggah").With("reason", "ALREADY_UPLOADED")
	}
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, bytes.NewReader(body)); err != nil {
		f.Close()
		_ = os.Remove(p)
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	httpx.NoContent(w)
	return nil
}
