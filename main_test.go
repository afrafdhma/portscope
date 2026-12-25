package main

import (
	"net"
	"strings"
	"testing"
	"time"
)

func TestParsePortRange(t *testing.T) {
	ports, err := ParsePortRange("80, 22-24, 80, 443")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []int{22, 23, 24, 80, 443}
	if len(ports) != len(want) {
		t.Fatalf("got %v, want %v", ports, want)
	}
	for i := range want {
		if ports[i] != want[i] {
			t.Fatalf("index %d: got %d, want %d", i, ports[i], want[i])
		}
	}
}

func TestParsePortRangeInvalid(t *testing.T) {
	cases := []string{"", "0", "70000", "100-50", "abc"}
	for _, c := range cases {
		if _, err := ParsePortRange(c); err == nil {
			t.Errorf("expected error for input %q", c)
		}
	}
}

func TestScanPortsLocalListener(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to start listener: %v", err)
	}
	defer ln.Close()

	openPort := ln.Addr().(*net.TCPAddr).Port
	results := ScanPorts("127.0.0.1", []int{openPort}, 200*time.Millisecond, 2)
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	if !results[0].Open {
		t.Fatalf("expected port %d to be open", openPort)
	}
}

func TestFormatTable(t *testing.T) {
	results := []PortResult{
		{Port: 22, Open: false, Service: "ssh", Latency: 5},
		{Port: 80, Open: true, Service: "http", Latency: 1},
	}
	all := FormatTable(results, false)
	if !strings.Contains(all, "TUTUP") || !strings.Contains(all, "TERBUKA") {
		t.Fatalf("expected both TUTUP and TERBUKA in table:\n%s", all)
	}
	only := FormatTable(results, true)
	if strings.Contains(only, "TUTUP") || !strings.Contains(only, "TERBUKA") {
		t.Fatalf("expected only TERBUKA in filtered table:\n%s", only)
	}
}
