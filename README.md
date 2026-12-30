# Blackdis

A Redis-like server written from scratch in Go using only the standard library. It is a learning project for TCP networking, concurrency and the Redis protocol (RESP).

## Current status

Blackdis accepts many clients at once on `127.0.0.1:6379`, parses RESP arrays of bulk strings, and handles `PING` (with an optional message), `ECHO`, `SET` (with optional `EX` expiry), `GET`, and `DEL` commands using an in-memory, thread-safe key-value store with lazy/background expiration and append-only file (`blackdis.aof`) persistence.

## Project structure

- `main.go` — TCP listener on `127.0.0.1:6379`, AOF load, expiry cleaner, and accept loop
- `server.go` — `Server` struct and per-connection read/dispatch loop
- `resp.go` — RESP parser and response writers
- `commands.go` — Command routing (`PING`, `ECHO`, `SET`, `GET`, `DEL`)
- `kvstore.go` — Thread-safe in-memory key-value store (`KVStore`) with TTL expiry
- `aof.go` — Append-only file (`AOF`) persistence and replay
- `kvstore_test.go`, `commands_test.go`, `resp_test.go`, `aof_test.go` — Unit and concurrency tests

## Roadmap

- [x] TCP server that replies `PONG` (2026-12-25)
- [x] Concurrent clients, with one goroutine each (2026-12-25)
- [x] Multiple requests over the same connection (2026-12-25)
- [x] RESP parser and `ECHO` (2026-12-27)
- [x] `SET`, `GET` and `DEL` (2026-12-28)
- [x] Key expiry (2026-12-29)
- [x] Append-only file persistence (2026-12-29)
- [ ] Snapshotting

## Future improvements

| Area | Current state |
| --- | --- |
| Resource limits | Word count and bulk length are capped; line length, memory, connection count, and idle timeouts aren't. |
| Durability | Startup AOF rewrite is implemented; no `fsync` policy, background AOF compaction, snapshotting, or half-written trailing entry handling yet. |
| Security | Listens on `127.0.0.1` only; no authentication (`AUTH`) or TLS. |
| Operations | No graceful shutdown, metrics, or replication. |

## Setup

You need Go and a command-line client (`valkey-cli` or `redis-cli`).

**Arch Linux**

```bash
sudo pacman -Syu go valkey
```

**Linux (Debian or Ubuntu)**

Install Go from [go.dev/dl](https://go.dev/dl/), then:

```bash
sudo apt install redis-tools
```

**macOS**

```bash
brew install go valkey
```

**Windows**

Use WSL with Ubuntu and follow the Debian or Ubuntu steps inside it.

Don't start a Redis or Valkey server, because Blackdis needs port `6379`.

## Running

```bash
go run .
```

In another terminal:

```bash
valkey-cli ping              # or: redis-cli ping
valkey-cli echo hello        # or: redis-cli echo hello
valkey-cli set mykey myval       # or: redis-cli set mykey myval
valkey-cli set temp 123 ex 10    # or: redis-cli set temp 123 ex 10
valkey-cli get mykey             # or: redis-cli get mykey
valkey-cli del mykey             # or: redis-cli del mykey
```

Expected output:

```text
PONG
"hello"
OK
OK
"myval"
(integer) 1
```

An `EOF` line in the server log after a client disconnects is normal.

## Testing

```bash
go test ./...
```