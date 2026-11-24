package phone

import "testing"

func TestNormalizeID(t *testing.T) {
	for in, want := range map[string]string{
		"0812-3456-7801":     "+6281234567801",
		"+62 813 1111 2202":  "+6281311112202",
		"6281522223303":      "+6281522223303",
		"0857 4444 0004":     "+6285744440004",
		"81234567890":        "+6281234567890",
		"(021) 555-0105":     "",
		"":                   "",
		"0812":               "",
		"0812-3456-7801 ext": "",
	} {
		if got := NormalizeID(in); got != want {
			t.Errorf("NormalizeID(%q) = %q, mau %q", in, got, want)
		}
	}
}
