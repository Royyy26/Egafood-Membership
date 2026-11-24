// Package phone menormalkan nomor HP Indonesia ke E.164 (+62…) untuk pencocokan customer dan member
// (Phase 1 A §4.7). Nomor yang tidak bisa dipastikan sebagai nomor seluler dikembalikan kosong; nilai
// aslinya tetap disimpan di kolom *_raw.
package phone

import "strings"

// NormalizeID: "0812-3456-7890", "+62 812 3456 7890", "62812…", "812…" → "+6281234567890".
// Hanya nomor seluler (awalan 8 setelah kode negara) dengan 9–13 digit nasional yang diterima.
func NormalizeID(raw string) string {
	var b strings.Builder
	for i, r := range strings.TrimSpace(raw) {
		switch {
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '+' && i == 0:
		case r == ' ' || r == '-' || r == '.' || r == '(' || r == ')':
		default:
			return ""
		}
	}
	d := b.String()
	switch {
	case strings.HasPrefix(d, "62"):
		d = d[2:]
	case strings.HasPrefix(d, "0"):
		d = d[1:]
	}
	if !strings.HasPrefix(d, "8") || len(d) < 9 || len(d) > 13 {
		return ""
	}
	return "+62" + d
}
