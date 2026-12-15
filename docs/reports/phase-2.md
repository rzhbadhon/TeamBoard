# Teamboard – Phase 2 report

## Summary

Phase 2 is complete: Teamboard now has tasks, comments and activity history on
top of Phase 1. The task API enforces every permission rule, `internal/week`
owns week/overdue math, and the React app gained the five-column team board
(drag-and-drop plus mobile status select, filters, New task), the My Week page
and a task details drawer with comments and history. The lead → member → lead
approval flow is covered by an HTTP test and wired in the UI.

## Checklist

- [x] Tables: tasks, comments, activity
- [x] `internal/week`: week start, work days, overdue + tests (incl. time zone edges)
- [x] Task API: create, edit, assign, delete, change status, approve
- [x] Blocked requires reason; Member cannot set Done; Review → Done only by Lead/Admin
- [x] Team board: 5 columns, drag-and-drop, mobile status buttons, filters (person, week), New task
- [x] My Week page
- [x] Task details panel: fields, comments, activity history
- [x] Carry over and overdue badges
- [x] Permission tests for all task actions (allowed + forbidden)
- [x] Seed ~30 fake tasks across statuses, some blocked and overdue
- [x] `docs/API.md` for task endpoints

## Advisor notes applied

- none received

## Decisions I made

- **`week_start` rule** → week of the due date, or week of creation without one. Editing a due date moves the task; clearing the due date keeps its week.
- **Carry over** → list query returns the selected week plus unfinished tasks from earlier weeks; finished older tasks disappear.
- **Done flow** → the status endpoint always refuses `done`; only the approve endpoint completes a `review` task. Reopening a done task is limited to leads/admins.
- **Blocked** → a non-empty reason (≤1000 chars) is required and is cleared when leaving Blocked; both changes are recorded in history.
- **Assignees** → must be enabled and belong to the task's team, so admins/viewers can never be assigned.
- **Board access** → the board is also available to admins and viewers (read-only for viewers), with a team selector; viewers can still comment, per the matrix.
- **Drag on desktop only** → `MouseSensor` for drag-and-drop; on touch screens each card shows a status select instead.
- **Due dates** → stored as `YYYY-MM-DD` text, interpreted in the configured time zone.
- **My Week** → shows the selected week (including done tasks) and carry-over (unfinished only).
- **Admin home** → Overview stays the admin home; Board was added to admin/viewer navigation.
- **Demo tasks** → seeded only when the tasks table is empty, so real data is never touched; all demo assignees belong to their task's team.
- **Comments** → viewers may comment anywhere, members only on their own tasks, leads only in their team (matrix enforced server-side).

## Tests and checks

- Go tests: 64 test functions, all passing. Coverage: week 94.1%, auth 92.2%, http 83.0%, service 81.6%, policy 81.1%, config 81.2%, db 50.0%.
- `go vet`: clean. `golangci-lint`: 0 issues.
- `govulncheck`: no vulnerabilities.
- Frontend: eslint clean, `tsc --noEmit` clean, vitest 22/22 passed, Vite build OK (345.8 kB JS, 105.8 kB gzipped).
- Acceptance flow tested over HTTP: lead creates → member moves to review → member approve is 403 → lead approves to done.
- CI: runs the same commands on GitHub after the push.

## How to check it myself (Windows)

1. `task seed` (or `go run ./cmd/teamboard seed`), then `task dev`.
2. Open <http://localhost:5173> and log in with the passwords printed by `teamboard seed`:
   - `lead` → Team board with Development tasks; drag a card between columns; use the person/week filters; create a task with New task.
   - `member` → My week; move a task with the status buttons; open a task to comment.
   - `viewer` → read-only board (team selector, no drag) and comments allowed.
   - `admin` → People/Teams plus the board across all teams.
3. Try blocking a task: a reason is required. Try moving a card to Done by dragging: the column refuses it; approve it from the drawer while it is in Review.
4. API: `http://localhost:8080/api/v1/tasks?week=2026-12-14` after logging in through the browser.

## Problems and risks

- Drag-and-drop is desktop-only by design; touch devices use the status select.
- The board for admins/viewers without a team filter mixes teams; cards do not show the team name yet.
- Status changes are optimistic-free: the card updates after the server answers (no offline support).
- In-memory limits and trusted-proxy caveats from Phase 1 still apply.

## Numbers

- Idle RAM: 13.9 MB working set / 47.2 MB private bytes (target < 50 MB).
- Binary: 38,434,304 bytes (~36.7 MiB), debug build with embedded UI.
- Go 1.26.12. Main modules unchanged from Phase 1 (gin, modernc.org/sqlite, goose, x/crypto, x/term).
- npm: added `@dnd-kit/core`; 22 frontend tests.

## Git

- Branch: `phase-2`
- Last code commit: `0e7da4b`
- Tag: `v0.2.0` (on the report commit; merged to `main`)

## Next phase plan

- Announcements, announcement reads and notifications tables.
- Overview dashboard with totals, team progress, needs-attention and seen-by counts; totals link to filtered task lists.
- Notification rules (new task, comment, returned from review, announcement), unread badge, mark-read.
- 30 s polling that pauses when the tab is hidden.
- Tests proving dashboard numbers equal task-list counts and notifications reach only the right users; update API docs.
