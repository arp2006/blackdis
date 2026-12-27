# Blackdis

A Redis-like server written from scratch in Go using only the standard library. It is a learning project for TCP networking, concurrency and the Redis protocol (RESP).

## Current status

Blackdis accepts many clients at once on port `6379`, parses RESP arrays of bulk strings, and handles `PING` (with an optional message) and `ECHO` commands. It does not store data yet.

## Project structure

- `main.go` — TCP listener on `:6379` and accept loop
- `server.go` — Per-connection read/dispatch loop
- `resp.go` — RESP parser and response writers
- `commands.go` — Command routing (`PING`, `ECHO`)

## Roadmap

- [x] TCP server that replies `PONG`
- [x] Concurrent clients, with one goroutine each
- [x] Multiple requests over the same connection
- [x] RESP parser and `ECHO`
- [ ] `SET`, `GET` and `DEL`
- [ ] Key expiry
- [ ] Append-only file persistence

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
valkey-cli ping         # or: redis-cli ping
valkey-cli echo hello   # or: redis-cli echo hello
```

Expected output:

```text
PONG
"hello"
```

An `EOF` line in the server log after a client disconnects is normal.