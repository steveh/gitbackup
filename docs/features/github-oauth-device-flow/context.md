# GitHub OAuth Device Flow - Context & Decisions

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

| File | Role |
|---|---|
| `client.go:22–73` | OAuth/keyring constants and all four functions |
| `client.go:113–152` | `newGitHubClient` — calls `getOrCreateGitHubToken` |
| `go.mod:6–7` | `github.com/cli/oauth` and `github.com/99designs/keyring` deps |

---

## Important Decisions

**GitHub-only interactive auth:** Only GitHub has a device flow. GitLab, Bitbucket, and Forgejo `log.Fatal` immediately if their env vars are absent. The asymmetry is intentional.

**Hardcoded OAuth client ID (`client.go:23`, `"7b56a77c7dfba0800524"`):** Public GitHub OAuth Apps intentionally expose the client ID — no client secret is needed for the device flow. Not a security concern; worth a code comment.

**Keyring key = `"GITHUB_TOKEN"`:** The key stored in the OS keyring is the string `"GITHUB_TOKEN"`. This mirrors the env var name and is derived at `client.go:55` / `68` as `service + "_TOKEN"`.

**`admin:org` scope hardcoded (`client.go:27`):** Required by the `github-user-migration` feature for org migration. The two features are implicitly coupled through this scope.

---

## Gotchas & Learnings

- **Headless servers:** If no OS keyring daemon is running, `getToken` fails silently (triggers device flow), then `saveToken` fails with `log.Fatal`. The user never sees "keyring unavailable" — they see an interactive prompt that crashes at the end.
- **Unconditional `saveToken` call (`client.go:144`):** `saveToken` runs on every run where `GITHUB_TOKEN` env var is absent, even if the token came from the keyring. Re-writes the keyring entry unnecessarily. Some Linux KWallet configs prompt the user for a password on keyring write.
- **`startOAuthFlow` panics (`client.go:32`, `40`):** Any network error or user-cancelled flow produces a stack trace, not a clean error message.
- **No expiry handling:** A stale token in the keyring will cause silent 401 failures on every run. No detection or clear mechanism exists short of manually deleting the entry from the OS keyring.
- **Scopes affect org migration:** Removing `admin:org` from the device flow would break org-level GitHub migration. Any scope change must account for this.

---

*This context file was created retrospectively by analyzing existing code.*
