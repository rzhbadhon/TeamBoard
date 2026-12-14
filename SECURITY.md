# Security Policy

## Supported versions

Teamboard is in early development. Security fixes land on the `main` branch and
in the latest release.

| Version | Supported |
| ------- | --------- |
| latest  | ✅        |

## Reporting a vulnerability

Please **do not** open a public issue for security problems.

Use GitHub's private vulnerability reporting: go to the repository's
**Security** tab → **Report a vulnerability**. If that is not available,
contact the maintainer privately through GitHub.

Include:

- what you found and where (file, endpoint, version),
- steps to reproduce,
- impact you think it has,
- any suggested fix.

You can expect an acknowledgement within a few days. Once a fix is ready it is
released together with a credit for the reporter (unless you prefer to stay
anonymous).

## Security baseline of the project

- Passwords hashed with argon2id; minimum length 10.
- Server-side sessions, HttpOnly/SameSite cookies, CSRF token on all writes.
- Strict security headers, server-side permission checks in `internal/policy`.
- Login rate limiting per IP + username.
- No default credentials: the first admin is created with
  `teamboard create-admin`.
- Uploads (Phase 4): size limit, allow-list, content sniffing, permission
  checked downloads.
