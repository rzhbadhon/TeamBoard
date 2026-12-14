# Code health metrics

Generated from the working tree (frontend redesign included). "Hand-written Go" excludes tests and the generated `internal/store` package.

## Size

| Area | Files | Lines |
|---|---:|---:|
| Hand-written Go (cmd, internal except store, web/embed.go) | 36 | 5,136 |
| Go tests | 19 | 3,636 |
| Generated Go (sqlc store) | 12 | 1,724 |
| TypeScript / TSX / CSS (`web/src`) | 37 | 6,554 |
| SQL migrations | 4 | 148 |
| All Go including tests and generated code | 67 | 10,496 |

Go test functions: **77**.

## Largest source files

| File | Lines | Bytes |
|---|---:|---:|
| `web/src/styles/app.css` | 2,221 | 40,060 |
| `internal/service/tasks.go` | 676 | 20,770 |
| `web/src/components/TaskDetailsPanel.tsx` | 575 | 21,162 |
| `web/src/pages/PeoplePage.tsx` | 441 | 15,182 |
| `internal/service/tasks_test.go` | 433 | 14,668 |
| `internal/service/phase3_test.go` | 390 | 13,813 |
| `cmd/teamboard/main.go` | 325 | 8,180 |
| `internal/store/tasks.sql.go` | 325 | 7,316 |
| `internal/store/users.sql.go` | 311 | 7,297 |
| `web/src/i18n/strings.ts` | 295 | 8,578 |
| `internal/service/users.go` | 286 | 7,910 |
| `web/src/pages/TeamBoardPage.tsx` | 274 | 9,700 |

## Static checks

- `gofmt -l`: no output (all files formatted).
- `go vet ./cmd/... ./internal/... ./migrations/... ./web`: exit 0, no output.
- Handlers containing SQL keywords: none — all SQL goes through `internal/store` via the service layer.
- TODO/FIXME/XXX/HACK comments in hand-written code and docs: 0
- Prettier `--check`: 22 files would be reformatted (CI does not run Prettier; see AUDIT.md).
- `go list ./...` includes `web/node_modules/flatted/golang/pkg/flatted`; CI and Taskfile use explicit package paths (`./cmd/... ./internal/... ./migrations/... ./web`) and are unaffected.
