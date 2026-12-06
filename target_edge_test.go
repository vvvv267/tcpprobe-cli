package main

import (
	"strings"
	"testing"
)

func TestLoadTargetsEmptyInput(t *testing.T) {
	targets, err := LoadTargets(strings.NewReader(""))
	if err != nil {
		t.Fatalf("LoadTargets: %v", err)
	}
	if len(targets) != 0 {
		t.Fatalf("got %d targets from empty input", len(targets))
	}
}

func TestLoadTargetsCommentOnly(t *testing.T) {
	targets, err := LoadTargets(strings.NewReader("# nothing here\n\n"))
	if err != nil {
		t.Fatalf("LoadTargets: %v", err)
	}
	if len(targets) != 0 {
		t.Fatalf("got %d targets from comment-only input", len(targets))
	}
}

func TestParseTargetKeepsIPv6Brackets(t *testing.T) {
	got, err := ParseTarget("[2001:db8::1]:8443")
	if err != nil {
		t.Fatalf("ParseTarget: %v", err)
	}
	if got.Addr() != "[2001:db8::1]:8443" {
		t.Fatalf("Addr() = %q", got.Addr())
	}
}

func TestParseTargetRejectsEmptyPort(t *testing.T) {
	if _, err := ParseTarget("example.org:"); err == nil {
		t.Fatal("expected empty port to be rejected")
	}
}
