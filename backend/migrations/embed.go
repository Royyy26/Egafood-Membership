// Package migrations menyematkan file migrasi goose ke dalam biner (perintah `membership migrate`).
package migrations

import (
	"embed"
	"io/fs"
	"strconv"
	"strings"
)

//go:embed *.sql
var FS embed.FS

// Latest mengembalikan nomor migrasi tertinggi yang ada di biner. API menolak berjalan bila
// database tertinggal dari angka ini.
func Latest() (int64, error) {
	entries, err := fs.ReadDir(FS, ".")
	if err != nil {
		return 0, err
	}
	var max int64
	for _, e := range entries {
		num, _, ok := strings.Cut(e.Name(), "_")
		if !ok {
			continue
		}
		if n, err := strconv.ParseInt(num, 10, 64); err == nil && n > max {
			max = n
		}
	}
	return max, nil
}
