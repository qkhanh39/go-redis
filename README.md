# redis-clone

A Redis-compatible server written in Go. It speaks the RESP protocol over TCP
and supports strings, lists, and streams, with RDB persistence, key expiry,
blocking commands, and a small set of common commands.

## Features

- **RESP protocol** — parses and encodes RESP2 arrays/bulk strings with
  hardened input handling (malformed input returns an error instead of
  panicking).
- **Data types** — strings, lists, and streams.
- **Persistence** — RDB load on startup and `SAVE` / `BGSAVE` to disk.
- **Expiry** — per-key TTL with lazy expiry plus a periodic active-expiry
  sweep.
- **Blocking commands** — `BLPOP` and `XREAD BLOCK`.
- **Concurrency-safe** — all store access is guarded by a mutex.

## Supported commands

| Command | Notes |
| --- | --- |
| `PING` | returns `PONG` |
| `ECHO` | echoes a message |
| `SET` | supports `NX`, `XX`, `EX`, `PX` |
| `GET` | |
| `DEL` | one or more keys |
| `EXISTS` | one or more keys |
| `EXPIRE` | set a TTL (seconds) |
| `TTL` | remaining TTL (`-2` missing, `-1` no TTL) |
| `INCR` / `DECR` | integer increment / decrement |
| `APPEND` | append to a string |
| `STRLEN` | string length |
| `RPUSH` / `LPUSH` | list push (one or more values) |
| `LPOP` | optional count |
| `LRANGE` | supports negative indices |
| `LLEN` | |
| `BLPOP` | blocking, with timeout |
| `TYPE` | |
| `XADD` | stream append (`*` or explicit ID) |
| `XRANGE` | `-` / `+` bounds supported |
| `XREAD` | supports `BLOCK` and `$` |
| `KEYS` | glob patterns (`*`, `?`) |
| `CONFIG GET` / `CONFIG SET` | `dir`, `dbfilename` |
| `SAVE` / `BGSAVE` | RDB persistence |

## Build & run

```sh
go build -o redis-clone ./cmd
./redis-clone
```

By default the server listens on `localhost:6379` and uses `/tmp/dump.rdb`
for persistence.

### Flags

| Flag | Default | Description |
| --- | --- | --- |
| `-addr` | `localhost` | bind address |
| `-port` | `6379` | bind port |
| `-dir` | `/tmp` | RDB directory |
| `-dbfilename` | `dump.rdb` | RDB file name |

Example:

```sh
./redis-clone -addr 127.0.0.1 -port 6380 -dir ./data -dbfilename dump.rdb
```

## Persistence

- On startup the server loads `<dir>/<dbfilename>` if it exists.
- `SAVE` writes the dataset synchronously; `BGSAVE` does it in the background.
- String and list entries are persisted. Stream entries are in-memory only and
  are not written to the RDB file.

The RDB format used here is a simplified, project-specific format (not
byte-compatible with upstream Redis RDB).

## Running tests

```sh
go test ./...
go test -race ./...
```

The suite includes unit tests (protocol, storage) and integration tests that
boot a real server on a random port and drive it over TCP.

## Project layout

```
go-redis/
├── cmd/
│   └── main.go                      entry point, flag parsing
├── internal/
│   ├── command/                     one file per command + dispatcher
│   │   ├── dispatcher.go            routes parsed commands to handlers
│   │   ├── errors.go                shared error-reply helpers
│   │   ├── ping.go                  PING
│   │   ├── echo.go                  ECHO
│   │   ├── set.go                   SET (NX/XX/EX/PX)
│   │   ├── get.go                   GET
│   │   ├── del.go                   DEL
│   │   ├── exists.go                EXISTS
│   │   ├── expire.go                EXPIRE, TTL
│   │   ├── incr.go                  INCR, DECR
│   │   ├── append.go                APPEND, STRLEN
│   │   ├── rpush.go                 RPUSH
│   │   ├── lpush.go                 LPUSH
│   │   ├── lpop.go                  LPOP
│   │   ├── lrange.go                LRANGE
│   │   ├── llen.go                  LLEN
│   │   ├── blpop.go                 BLPOP
│   │   ├── type.go                  TYPE
│   │   ├── xadd.go                  XADD
│   │   ├── xrange.go                XRANGE
│   │   ├── xread.go                 XREAD
│   │   ├── keys.go                  KEYS (glob)
│   │   ├── config.go                CONFIG GET/SET
│   │   └── save.go                  SAVE, BGSAVE
│   ├── config/
│   │   └── config.go                Dir, DBFilename
│   ├── protocol/
│   │   ├── resp.go                  RESP encoder
│   │   ├── parser.go                RESP parser (hardened)
│   │   ├── resp_test.go
│   │   └── parser_test.go
│   ├── rdb/
│   │   ├── rdb.go                   RDB load
│   │   └── writer.go                RDB save
│   ├── server/
│   │   ├── server.go                TCP server, shutdown, expiry sweep
│   │   └── server_test.go           integration tests (real TCP)
│   └── storage/
│       ├── entry.go                 Entry/Stream types, ID parsing
│       ├── store.go                 in-memory store (mutex-guarded)
│       └── store_test.go            unit + concurrency (-race) tests
├── .gitignore
├── README.md
└── go.mod
```
