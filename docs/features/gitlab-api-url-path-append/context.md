# GitLab API URL Path Append - Context & Decisions

**Last Updated:** 2026-05-31
**Current Phase:** Retrospective Documentation
**Status:** Documented (Existing Feature)

---

## Quick Status

**What's Done:**
- Feature fully implemented (`client.go:92–109`)
- Retrospective documentation created

**What's Next:**
- Fix sub-path handling / remove redundant append (see implementation.md)

**Blockers:**
- None

---

## Key Files

- `client.go:92–109` — `parseGitHostURL`: parse + GitLab path append
- `client.go:75–90` — `newClient`: sole caller
- `client_test.go:14–63` — `TestNewClient`: happy-path coverage only
- `options.go:24–28` — `--githost.url` flag (misleading usage string)

---

## Important Decisions

**`url.ResolveReference` for append:** RFC 3986 path resolution handles trailing-slash cases. Works for clean URLs; breaks for sub-paths without trailing slash (last segment is replaced, not appended to).

**Redundant append:** The go-gitlab SDK (`setBaseURL`) already appends `api/v4/` if the path doesn't already end with it. The append in `parseGitHostURL` is therefore redundant and causes a double-append if the user supplies a URL already containing `/api/v4/`.

**`log.Fatalf` on parse error:** Practically unreachable because `url.Parse` accepts almost any string. Malformed URLs (bare hostnames, no scheme) pass silently with empty `Host`.

---

## Gotchas & Learnings

- `https://host/gitlab` (sub-path, no trailing slash) → `ResolveReference("api/v4/")` produces `https://host/api/v4/` — the `/gitlab` segment is **replaced**, not appended to. Users with sub-path GitLab installations will get broken API calls silently.
- `https://host/api/v4/` → produces `https://host/api/v4/api/v4/` — double-append. Users following the go-gitlab SDK README example will be broken.
- Simplest fix: remove lines 104–107 from `parseGitHostURL` entirely. The SDK handles the append correctly in all cases.
- `--githost.url` usage string says "DNS of the custom Git host" — should say "Full URL (e.g. https://gitlab.mycompany.com)".

---

*This context file was created retrospectively by analyzing existing code.*
