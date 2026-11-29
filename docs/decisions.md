# Design notes

Each note records what was chosen, why, and what was rejected.

## Task instead of make

- **Chose:** a Taskfile (`task up`, `task test`, `task chaos`).
- **Why:** development happens natively on Windows. Task is a single binary that runs
  the same on Windows, macOS, Linux and CI, with its own built-in shell.
- **Rejected:** make, because on Windows its recipes run in cmd.exe and need GNU tools.

## Migrations embedded in the binary

- **Chose:** plain SQL files embedded with `go:embed` and applied at startup, tracked
  in `schema_migrations`, serialized with a Postgres advisory lock.
- **Why:** no extra tool to install, and tests migrate their own database. The lock
  stops parallel test packages from migrating at the same time.
- **Rejected:** a migration tool such as golang-migrate or goose for now. Revisit if
  down-migrations or more complex changes are needed.

## Integration tests opt in with an environment variable

- **Chose:** Postgres tests run when `LEDGERFLOW_TEST_DATABASE_URL` is set (`task test`
  and CI set it) and are skipped otherwise.
- **Why:** `go test ./...` still works on a fresh clone without Docker, while
  `task test` and CI always exercise the real database.
- **Rejected:** testcontainers, which adds startup time and another dependency for
  little gain at this stage.

## Temporal dev server in docker-compose

- **Chose:** the `temporalio/temporal` CLI image running `server start-dev`, pinned to
  the same version as the local CLI.
- **Why:** one `task up` starts everything, with no local Temporal install needed.
- **Note:** it uses an in-memory store, so workflow history is lost on restart. Phase 2
  adds `--db-filename` on a volume if the chaos test needs the server to survive restarts.
