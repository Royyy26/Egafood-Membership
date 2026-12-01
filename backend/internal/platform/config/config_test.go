package config

import "testing"

func TestIsLoopbackAddr(t *testing.T) {
	tests := []struct {
		addr string
		want bool
	}{
		{"127.0.0.1:18080", true},
		{"localhost:18080", true},
		{"[::1]:18080", true},
		{":18080", false},
		{"0.0.0.0:18080", false},
		{"192.168.1.10:18080", false},
		{"not-an-address", false},
	}
	for _, tt := range tests {
		t.Run(tt.addr, func(t *testing.T) {
			if got := isLoopbackAddr(tt.addr); got != tt.want {
				t.Fatalf("isLoopbackAddr(%q) = %t, want %t", tt.addr, got, tt.want)
			}
		})
	}
}
