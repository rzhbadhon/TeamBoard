# Teamboard – Phase 6 report

## Summary
All seven fixes landed, the app was rebuilt on a new light design system (tokens + shared UI components), and every screen was redesigned: overview, team board, my week, task drawer, login, plus the mobile layouts. All checks are green.

## Fixes
1. **Drawer a11y** – Escape and backdrop click close it, focus is trapped inside, focus returns to the opening card. Helpers unit-tested (`web/src/lib/focus.test.ts`) and verified in Chromium (Tab×12 stays inside; focus back on `.task-card`).
2. **Memory** – Added dev-only `serve --pprof`, profiled `/dashboard` with 5,000 requests on the seeded database: heap-in-use 2.5 MB → 3.0 MB, goroutines 8 → 8, ~68 KB allocated/request (32% in `ListTasks`, the rest auth/JSON). **No leak** – the earlier "136 MB" figure was GC high-water/RSS, not retained memory. Aggregation now runs in one pass; added `internal/http/soak_test.go` (5,000 requests, fails above 40 MB; measured ≈3.5 MB).
3. **Seed** – refuses in production, random per-run password printed once, startup warning when demo accounts exist in production; `DemoPass1234` removed from code and every doc.
4. **/auth/me noise** – server sets a non-secret `teamboard_signed_in` hint cookie; a signed-out login page never calls `/auth/me` (verified: no 4xx on the login page).
5. **`teamboard dev-reset`** – added, refuses in production, run it (wiped db + uploads, re-seeded).
6. **docs/VERIFY.md** – CI-only checks + Windows (WSL/Docker) commands.
7. **Binary** – `-trimpath -ldflags="-s -w"` in Taskfile (+goreleaser `-trimpath`): 40,051,200 → 27,863,040 bytes (−30.4%).

## Screens
New `tokens.css` (only colour source; 0 hex values elsewhere) and `components/ui/` (app shell, sidebar w/ green pill + collapse, topbar search/bell/menu, cards, StatCards, pills, badges, avatars, lists, tables, drawer, drop zone, empty states, SVG mini-charts). Overview: 4 StatCards with mini visuals, stacked weekly chart, needs-attention, announcements, members table. Board: week switcher, avatar-stack person filter, 5 surface-2 columns, DnD, mobile status tabs. My Week: greeting, 3 stat cards, day-grouped list with "Move to" menus. Drawer: info grid, segmented status pills, drop-zone upload, chat-style comments, timeline. Login: single 420px card. Mobile: bottom tab bar, 2×2 stat grid.

## Checks
go vet ✓ · go test ✓ · golangci-lint 0 issues · eslint ✓ · tsc ✓ · vitest 30/30 ✓ · vite build ✓ · screenshots in `docs/audit/phase-6/` (7 required + 4 extra pages).

## Responsive pass (follow-up, mobile)
- Observed at 390x844 with a DOM audit, then fixed: stat cards compacted (~175px, were ~210) so content starts mid-screen, all touch targets raised to 40px, the board status tab strip now wraps instead of being cut off, My Week stat cards sit 2-per-row, members/people tables drop low-value columns on phones instead of scrolling sideways, announcement meta wraps, the board header compacts, and page subtitles hide on phones.
- Re-verified: 35/35 page-width combinations with zero horizontal overflow; drawer a11y and no console errors still green.

## Responsive pass (follow-up)
- Automated overflow audit across 8 widths (1920-390) x 7 pages: zero horizontal overflow. Fixes: fluid `auto-fit` stat grid, ratio-based content rows that stack below 1150px, shrinkable card headers (`flex: 0 1 auto`), search fields that shrink, board columns at `minmax(180px, 1fr)`, scroll-capped lists/tables, icon-only stat buttons and a 2x2 stat grid on phones, and an anchored `.visually-hidden` label that previously escaped its scroll container and widened the page (`/people` at 390px).
- Dashboard is compacted (tighter chart rows, capped lists) so the stats and weekly chart sit above the fold at 1440x900; the page scrolls only when content exceeds the window height.

## Not done / notes
- The vision service returned HTTP 403 all session, so screenshots were verified by DOM geometry audits (overflow, clipping, sizes, contrast maths) instead of by eye.
- Red text on soft red uses one added token (`--red-strong`, AA) and green fills use `--accent-strong` (white text = 5.0:1); all other values are exactly as specified.
- `docs/PHASE_6_REDESIGN.md` was no longer present in docs/ when I finished.
