# Blackdis

A Redis-like server written from scratch in Go using only the standard library. It is a learning project for TCP networking, concurrency and the Redis protocol (RESP).

## Current status

Blackdis accepts many clients at once on `127.0.0.1:6379`, parses RESP arrays of bulk strings, and handles `PING` (with an optional message), `ECHO`, `SET` (with optional `EX` expiry), `GET`, `DEL`, `REWRITEAOF`, `FLUSHALL`, and `INFO` commands using an in-memory, thread-safe key-value store with lazy/background expiration, append-only file (`blackdis.aof`) persistence, and graceful shutdown.

## Project structure

- `main.go` — TCP listener on `127.0.0.1:6379`, AOF load/rewrite, expiry cleaner, and signal handling
- `server.go` — `Server` struct, `Serve` graceful shutdown, periodic AOF sync, and per-connection loop
- `resp.go` — RESP parser and response writers
- `commands.go` — Command routing (`PING`, `ECHO`, `SET`, `GET`, `DEL`, `REWRITEAOF`, `FLUSHALL`, `INFO`)
- `kvstore.go` — Thread-safe in-memory key-value store (`KVStore`) with TTL expiry
- `aof.go` — Append-only file (`AOF`) persistence, replay, rewrite, and clear
- `kvstore_test.go`, `commands_test.go`, `resp_test.go`, `aof_test.go`, `server_test.go` — Unit, concurrency, and shutdown tests

## Features

- Concurrent TCP server on `127.0.0.1:6379` (one goroutine per client, multiple requests per connection)
- RESP array-of-bulk-strings parser and response writers
- Core commands: `PING`, `ECHO`, `SET`, `GET`, `DEL`
- Key expiry via `SET ... EX`, lazy expiration on `GET`/`DEL`, and periodic background cleanup
- Append-only file (`blackdis.aof`) persistence with startup replay, incomplete trailing entry recovery, 1s `fsync`, `REWRITEAOF`, and `FLUSHALL`
- Graceful shutdown on `SIGINT`/`SIGTERM` (drains active connections and syncs/closes AOF)
- Runtime metrics via `INFO` (`connected_clients`, `total_commands_processed`, `keys`, `store_memory`, `heap_memory`)

## Future improvements

| Area | Current state |
| --- | --- |
| Resource limits | Word count and bulk length are capped; line length, memory, connection count, and idle timeouts aren't. |
| Durability | No configurable `fsync` policy (currently fixed at 1s), automatic background AOF compaction, or RDB snapshotting yet. |
| Security | Listens on `127.0.0.1` only; no authentication (`AUTH`) or TLS. |
| Operations | No replication yet. |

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