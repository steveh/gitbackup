# Forgejo Repo Backup - Context & Decisions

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

- `forgejo.go` — repo listing (`getForgejoRepositories`, `paginateForgejoRepositories`)
- `client.go:206–227` — client construction (`newForgejoClient`)
- `repositories.go:73–78` — provider dispatch
- `helpers.go:45–51` — username resolution
- `options.go:102–109` — CLI flag `--forgejo.repoType`
- `config.go:27` — `forgejoRepoType` field
- `config_file.go:61–63` — YAML `forgejo:` section
- `config_file.go:198–224` — validation

---

## Important Decisions

- **Paginator closure pattern**: `paginateForgejoRepositories` accepts a `func(page int)` closure, eliminating loop duplication between `user` and `starred` paths. Other providers inline their loops.
- **`SetForgejoVersion("")`**: Disables SDK version negotiation for compatibility with any Forgejo version. No code comment explains this; add one if touching this area.
- **URL construction**: Default base URL is assembled as `"https://" + knownServices["forgejo"]`. Unlike all other providers, Forgejo's client manually prepends the scheme rather than relying on the SDK default.

---

## Gotchas & Learnings

- The `"starred"` branch in `getForgejoRepositories` calls `log.Fatalf` on error instead of returning `(nil, error)` like every other branch. This exits the process and bypasses caller error handling.
- When `repoType == "starred"`, both `getUsername` (called from `handleGitRepositoryClone`) and `getForgejoRepositories` call `GetMyUserInfo()` — two identical API round-trips.
- `gitHostToken` is set as a side effect inside `newForgejoClient`. The ordering guarantee (set before `backUp` reads it) is implicit in `handleGitRepositoryClone`'s call sequence.
- No Forgejo-specific cases exist in `config_file_test.go`; the validate paths for `FORGEJO_TOKEN` and `forgejo.repo_type` are untested.

---

*This context file was created retrospectively by analysing existing code.*
