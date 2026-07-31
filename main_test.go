package main

import (
	"bytes"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTargets(t *testing.T, lines ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "targets.txt")
	body := strings.Join(lines, "\n") + "\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write targets: %v", err)
	}
	return path
}

func startListener(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			conn.Close()
		}
	}()
	return ln.Addr().String()
}

func TestRunJSONReport(t *testing.T) {
	addr := startListener(t)
	path := writeTargets(t, "# local listener", addr)

	var out, errOut bytes.Buffer
	if err := run([]string{"--json", "--attempts", "2", path}, &out, &errOut); err != nil {
		t.Fatalf("run: %v (stderr: %s)", err, errOut.String())
	}

	var rep report
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
		t.Fatalf("decode report: %v", err)
	}
	if len(rep.Targets) != 1 {
		t.Fatalf("got %d entries, want 1", len(rep.Targets))
	}
	entry := rep.Targets[0]
	if !entry.OK {
		t.Fatalf("target reported failure: %s", entry.Error)
	}
	if entry.Attempts != 2 {
		t.Fatalf("attempts = %d, want 2", entry.Attempts)
	}
	if entry.Target != addr {
		t.Fatalf("target = %q, want %q", entry.Target, addr)
	}
}

func TestRunTextOutput(t *testing.T) {
	addr := startListener(t)
	path := writeTargets(t, addr)

	var out, errOut bytes.Buffer
	if err := run([]string{path}, &out, &errOut); err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.Contains(out.String(), " ok ") {
		t.Fatalf("text output %q lacks an ok line", out.String())
	}
}

func TestRunRejectsBadInput(t *testing.T) {
	path := writeTargets(t, "example.org:443")
	var out, errOut bytes.Buffer
	if err := run([]string{"--workers", "0", path}, &out, &errOut); err == nil {
		t.Fatal("expected workers validation error")
	}
	if err := run([]string{filepath.Join(t.TempDir(), "absent.txt")}, &out, &errOut); err == nil {
		t.Fatal("expected missing file error")
	}
}

func TestRunRejectsEmptyTargetFile(t *testing.T) {
	path := writeTargets(t, "# only a comment")
	var out, errOut bytes.Buffer
	if err := run([]string{path}, &out, &errOut); err == nil {
		t.Fatal("expected empty target list error")
	}
}
