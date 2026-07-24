package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
)

// defaultPort is used when a target line omits an explicit port.
const defaultPort = "443"

// scannerBuffer caps a single target line so a malformed file cannot
// exhaust memory while scanning.
const scannerBuffer = 64 * 1024

// Target is one endpoint read from the targets file.
type Target struct {
	Host string
	Port string
}

// Addr renders the target as a dialable host:port pair.
func (t Target) Addr() string {
	return net.JoinHostPort(t.Host, t.Port)
}

// ParseTarget normalises one line into a Target. Callers strip comments.
func ParseTarget(line string) (Target, error) {
	line = strings.TrimSpace(line)
	if line == "" {
		return Target{}, fmt.Errorf("empty target")
	}
	host, port, err := net.SplitHostPort(line)
	if err != nil {
		// No port supplied; fall back to the default.
		if strings.Contains(line, ":") && !strings.HasPrefix(line, "[") {
			return Target{}, fmt.Errorf("bad target %q: %w", line, err)
		}
		host, port = strings.Trim(line, "[]"), defaultPort
	}
	if host == "" {
		return Target{}, fmt.Errorf("bad target %q: missing host", line)
	}
	if _, err := strconv.Atoi(port); err != nil {
		return Target{}, fmt.Errorf("bad target %q: port must be numeric", line)
	}
	return Target{Host: host, Port: port}, nil
}

// LoadTargets scans r line by line, skipping comments and blank lines.
func LoadTargets(r io.Reader) ([]Target, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 4096), scannerBuffer)

	var targets []Target
	for line := 1; scanner.Scan(); line++ {
		text := strings.TrimSpace(scanner.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		t, err := ParseTarget(text)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		targets = append(targets, t)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read targets: %w", err)
	}
	return targets, nil
}
