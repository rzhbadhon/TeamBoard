# Contributing to Teamboard

Thanks for helping out! Teamboard is a small, self-hosted team task manager
written in Go (Gin + SQLite) with a React frontend.

## Development setup

Requirements: Go 1.26+, Node 22+, npm.

```sh
git clone https://github.com/rzhbadhon/TeamBoard.git
cd TeamBoard
cp .env.example .env          # Windows: copy .env.example .env
npm --prefix web install
go run ./cmd/teamboard seed   # demo teams and accounts
```

Run both dev servers:

```sh
task dev
```

or in two terminals:

```sh
go run ./cmd/teamboard serve
cd web && npm run dev
```

The Vite dev server proxies `/api` to the Go server on `127.0.0.1:8080`.
`teamboard seed` prints a random password for each demo account (`admin`,
`lead`, `member`, `intern`, `ops`, `viewer`) once; copy them from the output.
`teamboard dev-reset` recreates the local database and prints new ones.

## Before opening a pull request

Run the full check suite:

```sh
task lint
task test
```

or directly:

```sh
go vet ./...
golangci-lint run
go test ./...
cd web && npm run lint && npm run typecheck && npm test && npm run build
```

- Keep the code style of the surrounding files; run `gofmt`.
- Add tests for behavior changes. Permissions must be tested for both allowed
  and forbidden cases.
- Permission rules belong in `internal/policy`, never in handlers.
- Use [Conventional Commits](https://www.conventionalcommits.org/):
  `feat:`, `fix:`, `docs:`, `test:`, `chore:`, `refactor:`.

## Database changes

Migrations live in `migrations/` (goose). Queries live in `internal/db/queries`
and generate code into `internal/store` with:

```sh
sqlc generate
```

Commit both the migration and the generated code. Keep
`internal/db/schema.sql` (the sqlc schema snapshot) in sync.

## Reporting bugs and security issues

Bugs: open an issue using the template. Security problems: do **not** open a
public issue; follow [SECURITY.md](SECURITY.md).

## Contributor agreement

Teamboard is **source-available** under the
[PolyForm Noncommercial License 1.0.0](LICENSE). By contributing you agree
that your contributions are licensed to the author, Razibul Hasan Badhon
([@rzhbadhon](https://github.com/rzhbadhon)), under terms that allow the
author to use, modify, and relicense your contributions — including under
commercial terms — without restriction. You keep the credit for your work and
you warrant that you have the right to submit it. You also agree to follow
the [Code of Conduct](CODE_OF_CONDUCT.md).
