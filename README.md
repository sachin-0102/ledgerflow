# LedgerFlow

A payout engine in Go: an idempotent double-entry ledger on PostgreSQL, with payouts
run as a Temporal saga. The goal is zero duplicate postings when workers crash and the
bank rail fails, shown by an automated chaos test.

**Status: Phase 0 (setup) complete.** The ledger, the payout saga and the chaos test
are not built yet. See [Roadmap](#roadmap).

## Run it

Prerequisites: Docker, Go and [Task](https://taskfile.dev). It runs on Windows,
macOS and Linux.

```sh
task up      # start Postgres and the Temporal dev server, wait until healthy
task test    # go vet + all tests, including Postgres integration tests
task ci      # the CI checks (go vet, go test -race) in a Linux container
task hello   # run the hello-world workflow end to end
task api     # accounts HTTP service on :8080
task down    # stop the stack (task reset also deletes the data volume)
```

The Temporal Web UI is at http://localhost:8233 while the stack is up.

Example against `task api`:

```sh
curl -X POST localhost:8080/accounts -d '{"name":"alice","currency":"INR"}'
curl localhost:8080/accounts/1
```

## Layout

```
cmd/api          accounts HTTP service (Phase 0 warm-up)
cmd/hello        runs the hello-world workflow with an in-process worker
internal/db      Postgres pool and embedded SQL migrations
internal/accounts  accounts store, HTTP handler and tests
internal/hello   hello-world workflow, activity and tests
docs/            design notes
```

## Tool versions

Tested with these versions. Newer patch releases should work.

| Tool | Version |
|---|---|
| Go | 1.27.4 |
| Docker Engine / Compose | 29.9.3 / v5.7.1 |
| Task | 3.54.0 |
| PostgreSQL image | `postgres:18.1-alpine` |
| Temporal CLI image | `temporalio/temporal:1.10.1` (server 1.32.2) |
| Temporal Go SDK | 1.52.0 |
| pgx | 5.13.0 |

## Roadmap

| Phase | Scope | Status |
|---|---|---|
| 0 | Repo, CI, hello-world workflow, Go basics | ✅ Done |
| 1 | Idempotent double-entry ledger over gRPC | Not started |
| 2 | Temporal payout saga and chaos test | Not started |
| 3 | Redis per-tenant rate limiting | Not started |
| 4 | Kubernetes (kind), tracing, metrics, load test | Not started |
| 5 | Write-up, results and demo | Not started |

Future work, out of scope for now: a transactional outbox to Kafka, and Helm charts.
