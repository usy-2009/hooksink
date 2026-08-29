# hooksink

Append-only webhook sink. It accepts POST bodies, writes one newline-delimited record per request, and rotates files before they exceed a byte limit.

## Quick start

```sh
go install github.com/usy-2009/hooksink@latest
hooksink --dir inbox --max-bytes 1048576
```

```sh
curl -sS -X POST http://127.0.0.1:8080/hook -H 'Content-Type: application/json' -d '{"event":"push","repo":"sink"}'
```

Response:

```json
{"file":"inbox/hook-000001.log","bytes":30}
```

## Flags

| Flag | Default | Notes |
| --- | --- | --- |
| `--dir` | `inbox` | Output directory. Created on start. |
| `--max-bytes` | `1048576` | Rotate before the next record would exceed this size. |
| `--addr` | `127.0.0.1:8080` | HTTP listen address. |
| `--path` | `/hook` | Endpoint path. Must start with `/`. |
| `--max-request-bytes` | `8388608` | Request body cap. |

## HTTP contract

| Status | Meaning |
| --- | --- |
| `200` | Record appended; JSON response names the file. |
| `400` | Empty body, oversized body, or read error. |
| `405` | Method other than `POST`. |
| `500` | Disk write or rotation failure. |

Records are raw payload bytes plus one trailing newline. The server does not parse or validate JSON. It also does not authenticate requests; bind it to a trusted address or put it behind a proxy.

Rotation happens before a write when the active file already has data and `size + len(payload) + 1` would exceed `--max-bytes`. A single payload larger than the limit gets its own oversized file. Restarting scans the highest `hook-*.log` index and appends there when possible.

## Layout

- `main.go` - flags and HTTP handler
- `sink.go` - append, rotation, restart scan
- `sink_test.go` - table tests for rotation and filename parsing

## Tests

```sh
go test ./...
```

Standard library only.
