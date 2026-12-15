# Teamboard – Phase 3 report

## Summary

Phase 3 is complete: the overview dashboard, announcements and in-app
notifications are live. Numbers on the dashboard are computed from the same
task list as the filtered board, so they cannot drift; notifications fire on
the right events and reach only the right users. The UI polls every 30 s while
the tab is visible.

## Checklist

- [x] Tables: announcements, announcement_reads, notifications
- [x] Overview dashboard (Viewer home) with totals, team progress, needs attention
- [x] Totals link to filtered task lists
- [x] Announcements: post (by role rules), audience (leads / everyone), seen-by count
- [x] Notifications: new task, comment, returned from review, announcement; unread badge; mark read
- [x] Polling every 30 s (pause when tab hidden)
- [x] Tests: dashboard numbers equal task-list counts; notification rules
- [x] Update API docs

## Advisor notes applied

- none received

## Decisions I made

- **Dashboard scope** → admin and viewer only (`CanViewDashboard`); leads and members get 403.
- **Shared buckets** → `done`, `in_progress`, `blocked`, `overdue` are defined once in `service/buckets.go` and used by both the dashboard and the new `bucket` filter on `/tasks`. Buckets intentionally overlap (blocked can also be overdue).
- **Needs attention** → up to 10 blocked or overdue tasks from the same week list.
- **Announcement audiences** → team (admins + that team), leads (admins, leads, viewers), everyone; seen-by derived from `announcement_reads`, marking read is idempotent.
- **Notification recipients** → new task notifies the assignee (not the creator); comment notifies the assignee and the team lead (not the commenter); returning from review notifies the assignee; approval does not; announcements notify the audience except the author; disabled users get none.
- **Notification failures are non-fatal** → a failed notification never breaks the task/announcement action.
- **UI reuse** → one `AnnouncementsPanel` on Overview, Board and My Week; one `TaskDetailsPanel` opened from dashboard attention items, board, week and notification links.
- **Polling** → one 30 s timer in `useVisiblePolling` that only fires when the tab is visible and also fires on `visibilitychange`.
- **Deep links** → totals link to `/board?week=…&bucket=…`; notifications open `/week?task=…` for members and `/board?task=…` for others.
- **Role composer** → admin sees all audience choices, lead only team, viewer leads/everyone, member none.

## Tests and checks

- Go tests: 72 test functions, all passing. Coverage: week 94.1%, auth 92.2%, http 83.5%, service 82.8%, policy 81.5%, config 81.2%, db 50.0%.
- HTTP test proves every dashboard total equals its `GET /tasks?bucket=…` list length, including per-team breakdowns.
- Notification tests cover assignee/creator/lead/commenter/audience/disabled-user cases, mark-read ownership and mark-all.
- `go vet`: clean. `golangci-lint`: 0 issues. `govulncheck`: no vulnerabilities.
- Frontend: eslint clean, `tsc --noEmit` clean, vitest 26/26 passed, Vite build OK (357.8 kB JS, 108.4 kB gzipped).
- Live smoke test with the built binary: dashboard totals matched all four bucket lists; viewer posted an announcement; member got the notification, marked it read (unread 1→0) and marked the announcement seen (seen-by 0→1); lead's dashboard request returned 403.

## How to check it myself (Windows)

1. `go run ./cmd/teamboard seed`, then `task dev`, open http://localhost:5173.
2. Log in as `viewer` with its seeded password: the overview shows four stat cards, team progress bars, a needs-attention list and the announcements feed. Click a stat card → board filtered by that bucket.
3. As `viewer`, post an announcement to Everyone using the composer.
4. As `member` or `lead`, see the bell badge in the top bar, open it, click the announcement → it opens the right page and the badge clears.
5. As `lead`, open the board: announcements appear below the columns; you can post to your own team. A member cannot post.
6. API: `GET /api/v1/dashboard` (viewer/admin only), `GET /api/v1/notifications`, `GET /api/v1/announcements`.

## Problems and risks

- Dashboard reads all in-scope tasks on every request; fine at demo scale, but a very large team would need SQL aggregates.
- Notifications are capped at 50 in the API; older ones remain in the database and can be marked read via the id.
- Polling is per page load (not a shared store): dashboard numbers refresh when the page is revisited, while the bell polls independently.
- In-memory rate limiting and trusted-proxy caveats from earlier phases still apply.

## Numbers

- Go test functions: 72. Frontend tests: 26.
- Binary: 38,551,552 bytes (~36.8 MiB), debug build with embedded UI.
- Frontend bundle: 357.8 kB JS (108.4 kB gzipped).
- Go 1.26.12; no new Go modules in Phase 3 (frontend dependencies unchanged).

## Git

- Branch: `phase-3`
- Last code commit: `494cfc7`
- Tag: `v0.3.0` (on the report commit; merged to `main`)

## Next phase plan

- Attachments table with size limit, type allow-list, content sniffing and permission-checked downloads.
- Mobile layout pass on every page; empty/loading/error states and delete confirmations.
- Accessibility pass: keyboard navigation, labels, focus styles, contrast.
- `backup` command using SQLite online backup plus uploads; restore script.
- Dockerfile (multi-stage, distroless, non-root, healthcheck) + docker-compose; GoReleaser config and release workflow.
- Measure RAM idle/light load and replace README placeholder with real screenshots.
