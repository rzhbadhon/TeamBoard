# API

Teamboard's JSON API is versioned under `/api/v1`. The same Go binary serves
this API and the React frontend.

## Conventions

- Requests and responses are JSON (`Content-Type: application/json`).
- Authentication uses the `teamboard_session` cookie (HttpOnly, SameSite=Lax,
  `Secure` in production). `POST /auth/login` sets it.
- Every state-changing request (`POST`, `PATCH`, `DELETE`) must send the
  session-bound CSRF token in the `X-CSRF-Token` header. `/auth/me` and the
  login response return it.
- Errors always have this shape:

```json
{ "error": { "code": "validation_error", "message": "the title is required" } }
```

| Code | HTTP status |
| --- | --- |
| `invalid_credentials`, `unauthorized` | 401 |
| `forbidden`, `invalid_csrf_token`, `password_change_required` | 403 |
| `not_found` | 404 |
| `conflict` | 409 |
| `validation_error` | 400 |
| `rate_limited` | 429 (+ `Retry-After`) |
| `internal_error` | 500 |

- The user object is always the safe view: `id, username, display_name,
  role, team_id, team_name, must_change_password, disabled, created_at`.
  Password hashes are never returned.
- Roles: `admin`, `lead`, `member`, `viewer`. Task statuses: `todo`, `doing`,
  `blocked`, `review`, `done`. Priorities: `low`, `normal`, `high`.
- Dates are `YYYY-MM-DD`; timestamps are RFC 3339 UTC.

## Health

`GET /healthz` → `200 {"status":"ok"}` (no auth, outside `/api/v1`).

## Meta

`GET /api/v1/meta` (public) → `{ "app_name", "timezone", "week_start", "work_days" }`.

## Auth

### POST /api/v1/auth/login

```json
{ "username": "lead", "password": "<the password printed by `teamboard seed`>" }
```

→ `200`

```json
{
  "user": { "id": 2, "username": "lead", "role": "lead", "...": "..." },
  "csrf_token": "…"
}
```

Sets the session cookie. Rate limited per IP + username (10 attempts / 15 min
by default) → `429` with `Retry-After`. Invalid credentials, unknown user or a
disabled account → `401 invalid_credentials`.

### GET /api/v1/auth/me

Requires the session cookie. → `200 { "user": …, "csrf_token": … }` or `401`.

### POST /api/v1/auth/logout

Requires auth + CSRF. Deletes the session and clears the cookie → `204`.

### POST /api/v1/auth/change-password

Requires auth + CSRF.

```json
{ "current_password": "old-password", "new_password": "at-least-10-chars" }
```

→ `204`. Clears `must_change_password` and signs out the user's other
sessions. While `must_change_password` is true, every other endpoint answers
`403 password_change_required`.

## People

### GET /api/v1/people

Any signed-in user. Returns the people they may pick in the UI:
everyone for admins and viewers, only their own team for leads and members.
Disabled accounts are excluded. → `{ "people": [ … ] }`

## Teams

- `GET /api/v1/teams` → `{ "teams": [{ "id": 1, "name": "Development" }] }`.
  Admins and viewers see every team; leads and members see only their own.
- `POST /api/v1/teams` (admin, CSRF) `{ "name": "Operations" }` → `201`.
- `PATCH /api/v1/teams/:id` (admin, CSRF) `{ "name": "Ops" }` → `200`.

## Users (admin only)

- `GET /api/v1/users` → `{ "users": [ … ] }` (includes disabled accounts).
- `POST /api/v1/users` (CSRF):

```json
{
  "username": "newperson",
  "display_name": "New Person",
  "password": "temporary-password",
  "role": "member",
  "team_id": 1
}
```

→ `201`. Leads and members need `team_id`; admins and viewers must not have a
team. The new user must change the password on first login.

- `PATCH /api/v1/users/:id` (CSRF) `{ "display_name", "role", "team_id" }` →
  `200 { "user": … }`. The last enabled admin cannot be demoted.
- `POST /api/v1/users/:id/reset-password` (CSRF)
  `{ "new_password": "…" }` → `204`. Forces a change and kills the user's
  sessions.
- `POST /api/v1/users/:id/disable` / `enable` (CSRF) → `200 { "user": … }`.
  Hitting `:id` with an invalid number → `400`; unknown user → `404`.

## Tasks

### GET /api/v1/tasks

Query parameters (all optional): `team_id`, `assignee_id`, `status`,
`week` (any date inside the wanted week, `YYYY-MM-DD`), `bucket`
(`done`, `in_progress`, `blocked`, `overdue`).

Scope is always enforced: members get only their own tasks, leads only their
team's, admins and viewers everything. The week filter returns that week's
tasks **plus unfinished carry-over tasks from earlier weeks**. Buckets are
defined exactly as on the dashboard: `done` = status done; `in_progress` =
doing or review; `blocked` = status blocked; `overdue` = past due and not done
(buckets may overlap).

→ `200 { "tasks": [ … ] }`

### POST /api/v1/tasks

Lead of the team or admin, CSRF.

```json
{
  "team_id": 1,
  "assignee_id": 3,
  "title": "Write the docs",
  "description": "Optional",
  "priority": "high",
  "due_date": "2026-12-18"
}
```

→ `201 { "task": … }`. The assignee must belong to the task's team. The task's
week is the week of the due date (or of today without one).

### GET /api/v1/tasks/:id

Visible to its team's lead, its assignee, admins and viewers.

```json
{
  "task": { … },
  "comments": [{ "id": 1, "author_name": "Demo Lead", "body": "…", "created_at": "…" }],
  "activity": [{ "id": 1, "actor_name": "Demo Lead", "action": "status", "field": "status", "old_value": "review", "new_value": "done", "created_at": "…" }]
}
```

### PATCH /api/v1/tasks/:id

Lead of the team or admin, CSRF. Full replacement of editable fields:
`{ "title", "description", "priority", "assignee_id", "due_date" }`
(`due_date` may be `null`). → `200 { "task": … }`.

### DELETE /api/v1/tasks/:id

Lead of the team or admin, CSRF → `204`.

### POST /api/v1/tasks/:id/status

CSRF. `{ "status": "doing", "blocked_reason": "" }` → `200 { "task": … }`.

- Members may only move their own tasks and never to `done`.
- Moving to `blocked` requires a non-empty `blocked_reason`; leaving blocked
  clears it.
- `done` is rejected here: use the approve action.
- Reopening a done task is reserved for leads and admins.

### POST /api/v1/tasks/:id/approve

Lead of the team or admin, CSRF. Requires status `review` → `200 { "task": … }`
with `status: "done"` and `done_at` set.

### POST /api/v1/tasks/:id/comments

CSRF. Anyone who can comment on the task (admin, its team's lead, its
assignee, viewer). `{ "body": "Looks good" }` → `201 { "comment": … }`.

## Dashboard

### GET /api/v1/dashboard

Admin or viewer only (`403 forbidden` otherwise). Optional query `week`
(any date in the wanted week). → `200`:

```json
{
  "week_start": "2026-12-13",
  "totals": { "done": 3, "in_progress": 5, "blocked": 2, "overdue": 4 },
  "teams": [
    { "team_id": 1, "team_name": "Development", "total": 10,
      "done": 3, "in_progress": 5, "blocked": 2, "overdue": 4 }
  ],
  "needs_attention": [ { "id": 7, "title": "Fix session bug", "...": "..." } ]
}
```

Totals and team progress come from the same task list as `GET /tasks`, so each
number equals `GET /tasks?week=<week_start>&bucket=<name>`'s length.
`needs_attention` holds up to 10 blocked or overdue tasks.

## Announcements

### GET /api/v1/announcements

Any signed-in user. Returns only announcements the actor may see, newest
first, with `seen_by` counts and `seen_by_me`:

```json
{ "announcements": [
  { "id": 1, "author_id": 4, "author_name": "Demo Viewer", "team_id": null,
    "team_name": "", "title": "Quarterly update", "body": "…",
    "audience": "everyone", "seen_by": 2, "seen_by_me": false,
    "created_at": "2026-12-14T08:00:00Z" }
] }
```

Visibility: `everyone` → all; `leads` → admins, leads and viewers; `team` →
admins and that team's lead/members.

### POST /api/v1/announcements

CSRF. Admin posts to any audience; lead only `team` (own team); viewer only
`leads` or `everyone`; member never.

```json
{ "title": "Standup moved", "body": "10:00 from now on",
  "audience": "team", "team_id": 1 }
```

`team_id` is required for `audience: "team"`. → `201 { "announcement": … }`.
Every recipient who can see the announcement also gets a notification.

### POST /api/v1/announcements/:id/read

CSRF. Marks the announcement seen by the actor (idempotent) → `204`.
Invisible announcement → `403`; unknown id → `404`.

## Notifications

### GET /api/v1/notifications

Any signed-in user, newest first (max 50):

```json
{
  "notifications": [
    { "id": 1, "type": "task_assigned", "title": "New task: Write docs",
      "body": "", "link": "/week?task=3", "read": false,
      "created_at": "2026-12-14T08:00:00Z" }
  ],
  "unread_count": 1
}
```

Types: `task_assigned` (assignee of a new task, not the creator),
`comment` (assignee and team lead, not the commenter), `review_returned`
(assignee when a lead moves a review task back), `announcement` (everyone in
the audience except the author; disabled users none).

### POST /api/v1/notifications/:id/read

CSRF. Marks one of the actor's notifications read → `204`. Another user's
notification → `404`.

### POST /api/v1/notifications/read-all

CSRF. Marks all of the actor's notifications read → `204`.

## Attachments

Uploads are limited to `TEAMBOARD_MAX_UPLOAD_MB` (10 MB by default). Allowed
extensions: images (png/jpg/jpeg/gif/webp), PDF, Office (doc/docx/xls/xlsx/
ppt/pptx/odt/ods/odp) and text (txt/md/csv). The server sniffs the content and
rejects mismatches (e.g. a PNG renamed to PDF). Files are stored under random
names outside the database; downloads are authorized and served as
attachments with `Content-Disposition: attachment` and `nosniff`.

### POST /api/v1/tasks/:id/attachments

CSRF. `multipart/form-data` with a `file` field. Requires the same permission
as commenting on the task. → `201 { "attachment": { "id": 1, "task_id": 3,
"uploader_name": "Demo Member", "original_name": "notes.pdf",
"content_type": "application/pdf", "size_bytes": 18, "created_at": "…" } }`.

### GET /api/v1/tasks/:id/attachments

Visible to users who can see the task → `200 { "attachments": [ … ] }`.
Task details (`GET /api/v1/tasks/:id`) also include `attachments`.

### GET /api/v1/attachments/:id/download

Any user who can see the task → `200` with the raw file, an attachment
content disposition and `Cache-Control: private, no-store`.

### DELETE /api/v1/attachments/:id

CSRF. The uploader or a lead/admin of the task's team → `204`.

## Permission summary

| Action | Admin | Lead | Member | Viewer |
| --- | --- | --- | --- | --- |
| Manage users and teams | ✅ | ❌ | ❌ | ❌ |
| Create/edit/assign/delete tasks | all teams | own team | ❌ | ❌ |
| Change task status | all | own team | own tasks, not to done | ❌ |
| Approve review → done | ✅ | own team | ❌ | ❌ |
| See tasks | all | own team | own tasks | all |
| Comment | ✅ | own team | own tasks | ✅ |
| Post announcements | ✅ | own team | ❌ | leads or everyone |
| See dashboard | ✅ | ❌ | ❌ | ✅ |
