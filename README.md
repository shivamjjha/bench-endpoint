# Express vs Go vs Node HTTP — Microbenchmark

This repository contains three minimal web servers to benchmark raw request handling performance across:
- **Express** (`express/`)
- **Go (net/http)** (`go/`)
- **Node.js (built-in `http`)** (`node-http/`)

> Goal: run each server locally, hit the same endpoint under load, and compare requests-per-second (RPS), latency, and error rates.

---

## Project Layout

```
express/      # Express server (Node.js)
  app.js
  package.json
  package-lock.json

go/           # Go net/http server
  go.mod
  main.go

node-http/    # Node.js built-in http server
  app.js
```

---

## Prerequisites

- **Node.js** (v18+ recommended) and **npm**
- **Go** (1.20+ recommended)
- A load generator; pick one:
  - [`hey`](https://github.com/rakyll/hey) (HTTP load generator)
  - [`autocannon`](https://github.com/mcollina/autocannon) (Node-based, easy to install via `npx`)
  - [`wrk`](https://github.com/wg/wrk) (native; optional if you prefer it)
  - (`ab`/ApacheBench works too, but `autocannon`/`wrk` report richer stats.)

> All commands below assume you run them from the repository root in a Unix-like shell (macOS/Linux or WSL/PowerShell with env var equivalents).

---
