package main

import (
	"strings"
	"testing"
)

func TestParseTarget(t *testing.T) {
	cases := []struct {
		in   string
		addr string
		bad  bool
	}{
		{"example.org:443", "example.org:443", false},
		{"example.org", "example.org:443", false},
		{" 10.0.0.1:8080 ", "10.0.0.1:8080", false},
		{"[::1]:9000", "[::1]:9000", false},
		{"example.org:notaport", "", true},
		{":80", "", true},
		{"example.org:443:extra", "", true},
		{"", "", true},
	}
	for _, tc := range cases {
		got, err := ParseTarget(tc.in)
		if tc.bad {
			if err == nil {
				t.Errorf("ParseTarget(%q) accepted invalid input", tc.in)
			}
			continue
		}
		if err != nil {
			t.Errorf("ParseTarget(%q): %v", tc.in, err)
			continue
		}
		if got.Addr() != tc.addr {
			t.Errorf("ParseTarget(%q).Addr() = %q, want %q", tc.in, got.Addr(), tc.addr)
		}
	}
}

func TestLoadTargetsSkipsComments(t *testing.T) {
	input := "# edge\n\nexample.org:443\n10.0.0.1:80\n"
	targets, err := LoadTargets(strings.NewReader(input))
	if err != nil {
		t.Fatalf("LoadTargets: %v", err)
	}
	if len(targets) != 2 {
		t.Fatalf("got %d targets, want 2", len(targets))
	}
	if targets[1].Addr() != "10.0.0.1:80" {
		t.Errorf("second target = %q", targets[1].Addr())
	}
}

func TestLoadTargetsReportsLineNumber(t *testing.T) {
	_, err := LoadTargets(strings.NewReader("example.org:443\nbad:port\n"))
	if err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Fatalf("got %v, want error mentioning line 2", err)
	}
}

func TestLoadTargetsRejectsOversizedLine(t *testing.T) {
	long := strings.Repeat("a", scannerBuffer+1)
	if _, err := LoadTargets(strings.NewReader(long + "\n")); err == nil {
		t.Fatal("expected oversized line to abort the scan")
	}
}
