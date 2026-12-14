# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.0] - 2026-12-14

### Added

- Go module, Gin server, sqlc + goose + SQLite foundation and project layout.
- Environment-based configuration, `.env.example` and `docs/CONFIGURATION.md`.
- Database schema for users, teams, sessions and settings.
- argon2id password hashing, server-side sessions, CSRF protection, login rate
  limiting and security headers.
- CLI: `serve`, `migrate`, `create-admin`, `seed`.
- Login, logout and forced password change.
- `internal/policy` with the role/permission matrix and tests.
- Admin People page (add, edit role/team, reset password, disable) and Teams
  page (create, rename).
- React + Vite + TypeScript frontend with design tokens, self-hosted fonts,
  role-based sidebar layout and embedded production build.
- Demo seed data: teams Development, Interns, Operations and one community of
  fake accounts per role.
- Open-source files: README, AGPL-3.0 license, contributing guide, code of
  conduct, security policy, issue/PR templates, editor config.
- Taskfile, GitHub Actions CI (Go lint/vet/test, govulncheck, frontend
  lint/typecheck/test/build) and Dependabot.
- `docs/ARCHITECTURE.md` and the Phase 1 report.

[Unreleased]: https://github.com/rzhbadhon/TeamBoard/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/rzhbadhon/TeamBoard/releases/tag/v0.1.0
