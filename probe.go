package main

import (
	"context"
	"net"
	"time"
)

// Attempt records one dial against a target.
type Attempt struct {
	Duration time.Duration
	Err      error
}

// Result aggregates every attempt made for a single target.
type Result struct {
	Target   Target
	Attempts []Attempt
}

// OK reports whether the final attempt completed the handshake.
func (r Result) OK() bool {
	if len(r.Attempts) == 0 {
		return false
	}
	return r.Attempts[len(r.Attempts)-1].Err == nil
}

// Best returns the fastest successful latency, or zero when none succeeded.
func (r Result) Best() time.Duration {
	best := time.Duration(0)
	for _, a := range r.Attempts {
		if a.Err != nil {
			continue
		}
		if best == 0 || a.Duration < best {
			best = a.Duration
		}
	}
	return best
}

// Probe dials t up to attempts times, applying timeout to each dial.
func Probe(ctx context.Context, t Target, attempts int, timeout time.Duration) Result {
	res := Result{Target: t}
	dialer := net.Dialer{Timeout: timeout}
	for i := 0; i < attempts; i++ {
		start := time.Now()
		conn, err := dialer.DialContext(ctx, "tcp", t.Addr())
		elapsed := time.Since(start)
		if err == nil {
			conn.Close()
		}
		res.Attempts = append(res.Attempts, Attempt{Duration: elapsed, Err: err})
	}
	return res
}
