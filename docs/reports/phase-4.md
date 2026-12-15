# Teamboard – Phase 4 report

## Summary

Phase 4 is complete: task attachments with strict upload rules, a full mobile
and accessibility pass, backup/restore tooling, a production container and
release automation are in place. The README now shows real screenshots from
the running app instead of the placeholder.

## Checklist

- [x] Table: attachments; upload/download with all section 8 rules
- [x] Mobile layout pass on every page
- [x] Empty, loading, error states; delete confirmations
- [x] Accessibility pass: keyboard navigation, labels, focus styles, contrast
- [x] UI strings centralized
- [x] `backup` command using SQLite online backup + uploads folder; restore script
- [x] Dockerfile (multi-stage, distroless, non-root, healthcheck) + docker-compose
- [x] GoReleaser config + release workflow (binaries + GHCR image) on tag
- [x] Measure RAM idle and under light load; report numbers
- [x] Real screenshots in README and `docs/design/`

## Advisor notes applied

- none received

## Decisions I made

- **Upload rules** → extension allow-list (images, PDF, Office, text), MIME sniffing with `http.DetectContentType`, 10 MB cap (`TEAMBOARD_MAX_UPLOAD_MB`), random 64-hex stored names with `.bin`, 0600 mode, path-traversal guard, downloads only after `CanViewTask`, served with `Content-Disposition: attachment` and `nosniff`.
- **Who may upload/delete** → anyone who can comment on the task may upload; the uploader or a lead/admin of that team may delete (with a confirm dialog).
- **Attachment failure is isolated** → if the DB insert fails, the stored file is removed; a failed notification never breaks the underlying action.
- **Backups** → `teamboard backup <dir>` uses SQLite `VACUUM INTO` (consistent on a live WAL database), copies uploads recursively and writes a manifest; restore scripts stop first and require typing `YES`.
- **Container health** → distroless has no shell, so a real `teamboard healthcheck` subcommand performs `GET /healthz` and is used as the Dockerfile HEALTHCHECK.
- **Container cookies** → compose sets `TEAMBOARD_SECURE_COOKIES=false` for plain HTTP behind localhost; docs say to enable it under HTTPS.
- **Release** → GoReleaser builds linux/darwin/windows × amd64/arm64; a separate GHCR image job builds the same Dockerfile on tags. CI gained a packaging job (`docker compose config`, image build, `goreleaser check`) so packaging is validated even though Docker is not installed on this Windows machine.
- **Screenshots** → captured with the in-app browser from the running dev stack as viewer, lead and member; stored in `docs/design/` and embedded in the README.
- **Accessibility** → added a skip link, kept `:focus-visible` styles, aria labels on interactive controls and existing role-based navigation; all UI strings remain centralized in `strings.ts`.

## Tests and checks

- Go tests: 77 test functions, all passing (files package 86.1% coverage; service 82.4%; http 83.3%; other packages unchanged).
- `go vet`: clean. `golangci-lint`: 0 issues. `govulncheck`: no vulnerabilities.
- Frontend: eslint clean, `tsc --noEmit` clean, vitest 26/26 passed, Vite build OK (360.3 kB JS, 109.0 kB gzipped).
- Backup command tested locally: consistent DB snapshot, uploads copied, manifest written. Healthcheck command returned 0 against a live server.
- Attachments tested end to end: multipart upload, content-type mismatch rejection, list/details, authorized download with attachment headers, CSRF and permission checks, delete removing both row and file.
- CI: all three jobs green on the final commit (`Go lint, vet and tests`,
  `Frontend lint, typecheck, tests and build`, `Compose config, image build and
  release config`), including a successful production Docker image build on a
  GitHub runner.
- Release at tag `v0.4.0`: GoReleaser produced all six platform archives and
  `checksums.txt` (visible on the GitHub release). A rerun of the tagged
  workflow fails because the release already exists, which is expected.
- The GHCR image job at `v0.4.0` failed because `${{ github.repository }}` is
  `rzhbadhon/TeamBoard` (uppercase) and GHCR requires lowercase; the workflow
  now uses `${{ github.repository_owner }}/teamboard` for future tags.

## How to check it myself (Windows)

1. `task dev`, open http://localhost:5173, log in as `lead` with its seeded password, open a task and use the Attachments section to upload a PDF or image; download it again, then delete it (confirm dialog).
2. `task backup` → `./data/backup/` holds `teamboard.db`, `uploads/` and `manifest.json`.
3. `.\bin\teamboard.exe healthcheck` while the server runs → exit code 0.
4. With Docker installed: `docker compose -f deploy/docker-compose.yml up -d --build`, then open http://localhost:8080.
5. `task lint` and `task test` must pass.

## Problems and risks

- Docker is not installed on this Windows machine, so `docker compose up` could not be run locally; the CI packaging job now builds the image successfully on Ubuntu.
- The tagged Release workflow's GoReleaser job is not re-runnable for the same tag (the GitHub release already exists); its artifacts were produced on the first run. The GHCR image job needs the next tag to use the lowercase-image fix.
- Go heap grows under sustained API load: measured 14 MB idle (fresh process), 87 MB after 100 requests, 136 MB after 1000 dashboard requests (working set), with no plateau observed in 1000 requests. The <50 MB target is met at idle; a longer soak test is needed to distinguish GC retention from a leak.
- Office uploads are ZIP containers, so the sniffed type is `application/zip` for `.docx/.xlsx/.pptx/.od* uploads; other extensions cannot masquerade as those types.
- In-memory rate limiting and trusted-proxy caveats from earlier phases still apply.

## Numbers

- Go test functions: 77. Frontend tests: 26.
- Binary: 39,328,768 bytes (~37.5 MiB), debug build with embedded UI.
- Frontend bundle: 360.3 kB JS (109.0 kB gzipped).
- RAM: idle 14.0 MB working set / 47.1 MB private; after 1000 dashboard requests 135.9 MB / 167.6 MB.
- Go 1.26.12; no new Go modules in Phase 4 (one frontend package already added in Phase 2).

## Git

- Branch: `phase-4`
- Last code commit: `268e8e5` (plus `e9a99f9` for the phase features)
- Tag: `v0.4.0` (moved to the CI-green commit; merged to `main`)

## Next phase plan

- `deploy/DEPLOY.md`: generic Linux guide (binary + systemd and Docker options).
- Bind to `127.0.0.1` by default (already done) and document port changes.
- `deploy/caddy/Caddyfile.example` and a hardened `deploy/systemd/teamboard.service`.
- Daily backup example (systemd timer + cron, keep 14 days) and `scripts/preflight.sh`.
- Upgrade guide (backup → replace binary → migrations → verify) and an end-to-end run in a clean Linux container.
- Polish the README into a complete install/configure/contributing/roadmap page and tag `v1.0.0`.
