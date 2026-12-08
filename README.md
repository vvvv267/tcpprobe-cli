# tcpprobe-cli

A small TCP connect-latency probe. It reads a list of `host:port` targets,
dials each one from a bounded worker pool, and reports the fastest successful
attempt per target. Only the handshake is measured; nothing is sent after it.

Source: https://github.com/vvvv267/tcpprobe-cli

## Behaviour

- Targets come from a plain text file, one endpoint per line.
- Blank lines and lines starting with `#` are skipped by the scanner.
- A bare host defaults to port 443; `host:port` and `[v6]:port` both parse.
- `--workers` bounds concurrency; results still follow file order.
- `--attempts` dials each target repeatedly and keeps every latency sample.
- `--timeout` applies per dial, not to the whole run.
- Exit status stays 0 when some targets fail; failures appear in the report.

## Usage

    tcpprobe targets.txt --workers 16
    tcpprobe --json --attempts 5 --timeout 500ms targets.txt

A sample targets file:

    # edge nodes
    example.org:443
    10.0.0.7:8080
    [::1]:9000

Text output is one line per target: `host:port ok 12.4ms`, or
`host:port fail dial tcp ...` when the dial never connected.

## Output schema

    {
      "generated": "2024-05-02T10:00:00Z",
      "workers": 16,
      "targets": [
        {"target": "example.org:443", "ok": true, "best_ms": 12.4, "attempts": 3}
      ]
    }

`error` appears only on failed targets, so the report can be validated
against a JSON schema before it is parsed further.

## Caveats

- Latency is wall clock around `net.Dialer.DialContext`, so hostname targets
  include DNS resolution while literal addresses do not.
- Attempts run back to back with no backoff, which biases samples under load.
  Use `--attempts 1` for a single cold measurement.
- The scanner caps one line at 64 KiB; a longer line aborts the load.

## Tests

    go test ./...
