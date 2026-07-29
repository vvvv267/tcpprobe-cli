package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"sync"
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
	opts, path, err := parseOptions(args, stderr)
	if err != nil {
		return err
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	targets, err := LoadTargets(f)
	if err != nil {
		return err
	}
	if len(targets) == 0 {
		return errors.New("no targets found in " + path)
	}
	results := probeAll(context.Background(), targets, opts)
	if opts.json {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(buildReport(opts, results))
	}
	writeText(stdout, results)
	return nil
}

// probeAll fans targets out over opts.workers goroutines and keeps order.
func probeAll(ctx context.Context, targets []Target, opts options) []Result {
	results := make([]Result, len(targets))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for i := 0; i < opts.workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range jobs {
				results[idx] = Probe(ctx, targets[idx], opts.attempts, opts.timeout)
			}
		}()
	}
	for i := range targets {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	return results
}

// reportEntry is the machine-readable shape of one probed target.
type reportEntry struct {
	Target   string  `json:"target"`
	OK       bool    `json:"ok"`
	BestMS   float64 `json:"best_ms"`
	Attempts int     `json:"attempts"`
	Error    string  `json:"error,omitempty"`
}

// report is the document written by --json.
type report struct {
	Generated string        `json:"generated"`
	Workers   int           `json:"workers"`
	Targets   []reportEntry `json:"targets"`
}

func buildReport(opts options, results []Result) report {
	rep := report{
		Generated: time.Now().UTC().Format(time.RFC3339),
		Workers:   opts.workers,
		Targets:   make([]reportEntry, 0, len(results)),
	}
	for _, res := range results {
		entry := reportEntry{
			Target:   res.Target.Addr(),
			OK:       res.OK(),
			BestMS:   float64(res.Best().Microseconds()) / 1000,
			Attempts: len(res.Attempts),
		}
		if !entry.OK && len(res.Attempts) > 0 {
			entry.Error = res.Attempts[len(res.Attempts)-1].Err.Error()
		}
		rep.Targets = append(rep.Targets, entry)
	}
	return rep
}

func writeText(w io.Writer, results []Result) {
	for _, res := range results {
		if res.OK() {
			fmt.Fprintf(w, "%s ok %.1fms\n", res.Target.Addr(), float64(res.Best().Microseconds())/1000)
			continue
		}
		msg := "no attempts"
		if len(res.Attempts) > 0 {
			msg = res.Attempts[len(res.Attempts)-1].Err.Error()
		}
		fmt.Fprintf(w, "%s fail %s\n", res.Target.Addr(), msg)
	}
}
