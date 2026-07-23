package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"
)

// options holds every flag the probe accepts.
type options struct {
	workers  int
	attempts int
	timeout  time.Duration
	json     bool
}

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "tcpprobe:", err)
		os.Exit(1)
	}
}

// parseOptions validates the command line and returns the targets path.
func parseOptions(args []string, stderr io.Writer) (options, string, error) {
	fs := flag.NewFlagSet("tcpprobe", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: tcpprobe [flags] targets.txt")
		fs.PrintDefaults()
	}
	opts := options{}
	fs.IntVar(&opts.workers, "workers", 16, "concurrent probe workers")
	fs.IntVar(&opts.attempts, "attempts", 3, "dial attempts per target")
	fs.DurationVar(&opts.timeout, "timeout", 2*time.Second, "per-attempt dial timeout")
	fs.BoolVar(&opts.json, "json", false, "emit JSON instead of text")
	if err := fs.Parse(args); err != nil {
		return options{}, "", err
	}
	if fs.NArg() != 1 {
		return options{}, "", errors.New("expected exactly one targets file")
	}
	if opts.workers < 1 {
		return options{}, "", fmt.Errorf("workers must be >= 1, got %d", opts.workers)
	}
	if opts.attempts < 1 {
		return options{}, "", fmt.Errorf("attempts must be >= 1, got %d", opts.attempts)
	}
	return opts, fs.Arg(0), nil
}

func run(args []string, stdout, stderr io.Writer) error {
	_, _, err := parseOptions(args, stderr)
	return err
}
