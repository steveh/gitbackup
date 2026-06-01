# Known Services Default Hostname Registry - Context & Decisions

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

- `main.go:23–28` — `knownServices` map definition
- `backup.go:115` — `setupBackupDir` uses map for hostname-based directory naming
- `options.go:213` — `validateConfig` uses map as service name existence check
- `config_file.go:181–183` — `handleValidateConfig` same check for validate subcommand
- `client.go:213` — `newForgejoClient` uses map for Forgejo default base URL

---

## Important Decisions

**Dual-purpose map (enum + hostname table):**
`knownServices` acts as both the valid service name enumeration (validation callers check key existence only) and the default hostname source (directory setup and Forgejo client use the value). There is no separate type or constant set for valid service names.

**`setupBackupDir` called before `validateConfig`:**
`buildConfig` calls `setupBackupDir` at `options.go:207` before `main.go:40` calls `validateConfig`. An invalid service name with no custom URL causes `knownServices[*service]` to return `""`, and `setupBackupDir` creates `~/.gitbackup/` bare before the validation error is surfaced.

**Forgejo requires explicit URL; others use SDK defaults:**
GitHub/GitLab/Bitbucket SDKs have built-in defaults for `nil` host. Forgejo SDK requires an explicit non-empty base URL, so `newForgejoClient` pulls `knownServices["forgejo"]` directly and constructs the URL via string concatenation.

---

## Gotchas & Learnings

- Hard-coded service lists in error messages (`options.go:214`, `config_file.go:182`) will become stale if a fifth service is added to the map.
- Empty `gitHost` from an unknown service name does not cause `setupBackupDir` to error — it silently creates `~/.gitbackup/` without a host segment.
- The only place the map is accessed by a specific hard-coded key (not via `*service` variable) is `newForgejoClient` (`client.go:213`).
- No compile-time enforcement that `knownServices`, `newClient`, and `getRepositories` all enumerate the same services.

---

*This context file was created retrospectively by analyzing existing code.*
