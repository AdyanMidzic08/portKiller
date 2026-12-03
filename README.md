# portKiller

A small command-line tool written in Go that frees up ports by killing the processes listening on them.

Ever started a dev server and got `address already in use`? Just run `portKiller 3000` and move on.

## Features

- Kill the process(es) on one or more ports in a single command
- Handles multiple PIDs on the same port
- Colored terminal output
- Skips invalid (non-numeric) arguments instead of aborting

## Requirements

- [Go](https://go.dev/) (to build)
- Linux or macOS
- `lsof` and `kill` available in your `PATH`

## Installation

```bash
git clone https://github.com/AdyanMidzic08/portKiller
cd Port-Killer
go build -o portKiller
```

Optionally move the binary somewhere in your `PATH`:

```bash
sudo mv portKiller /usr/local/bin/
```

## Usage

```bash
portKiller <port>
portKiller <port1> <port2> ...
portKiller --help
```

### Examples

```bash
# Free port 8000
portKiller 8000

# Free several ports at once
portKiller 8000 3000 5000
```

Example output:

```
Port Killer is running...
Port Killer is searching on port: 8000
Killing PID: 12345
Process on Port 8000 killed!
```

> **Note:** Processes owned by another user (e.g. root) can only be killed with `sudo portKiller <port>`.

## How it works

1. For each port, `lsof -t -i :<port>` looks up the PIDs using it.
2. Each PID is terminated with `kill <pid>` (SIGTERM).

## Project structure

```
.
├── main.go                     # Entry point
├── cmd/root.go                 # Argument parsing, help, main loop
└── internal/
    ├── port/finder.go          # Finds PIDs on a port via lsof
    ├── process/killer.go       # Kills a process by PID
    └── ui/colors.go            # ANSI color codes
```
