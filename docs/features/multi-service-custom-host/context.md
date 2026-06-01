# Multi-Service Custom Host - Context & Decisions

**Last Updated:** 2026-05-31
**Current Phase:** Retrospective Documentation
**Status:** Documented (Existing Feature)

---

## Quick Status

**What's Done:**
- Feature fully implemented (existing code)
- Retrospective documentation created

**What's Next:**
- Review for potential improvements (see implementation.md)

**Blockers:**
- None

---

## Key Files

- `options.go:26–28` — `--githost.url` CLI flag declaration
- `config_file.go:40, 130` — YAML `githost_url` field and mapping
- `client.go:92–109` — `parseGitHostURL` (parses URL, appends `/api/v4/` for GitLab)
- `client.go:75–90` — `newClient` dispatcher
- `client.go:111–226` — per-service client constructors applying the URL
- `backup.go:104–134` — `setupBackupDir` (hostname → backup path)
- `main.go:23–28` — `knownServices` default hostname map
- `backup_test.go:141–246` — `setupBackupDir` tests
- `client_test.go:14–63` — `newClient` tests

---

## Important Decisions

- **GitLab-only `/api/v4/` append:** `parseGitHostURL` mutates the URL for GitLab before passing it to the constructor. Other services receive the URL as-is.
- **Forgejo SDK requires a URL at construction:** Unlike other SDKs that accept nil and use their own defaults, `forgejo.NewClient` requires a URL string. `newForgejoClient` falls back to `"https://codeberg.org"` when no custom URL is provided.
- **Backup directory keyed on hostname:** `setupBackupDir` uses `u.Host` from the custom URL (or `knownServices[service]` when absent) so that GitHub.com and GitHub Enterprise backups land in separate directories.

---

## Gotchas & Learnings

- `url.Parse` in Go rarely returns an error for malformed input — a URL like `"not-a-url"` parses without error but produces an empty host. `setupBackupDir` will then create a directory named `""` under the backup root. There is no validation guard.
- The `--githost.url` flag usage string says "DNS of the custom Git host" but accepts and requires a full URL with scheme (e.g. `https://github.mycompany.com`). Passing just a hostname will result in `parseGitHostURL` returning a URL with an empty host and a non-empty path, which will produce wrong behaviour for all services.
- Bitbucket custom-host wiring (`client.go:200–202`) exists but has no test coverage.

---

*This context file was created retrospectively by analyzing existing code.*
