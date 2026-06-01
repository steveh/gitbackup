# GitHub Migration Creation Retry - Context & Decisions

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

- `user_data.go:49–78` — retry loop inside `createGithubUserMigration`
- `main.go:15` — `defaultMaxUserMigrationRetry = 5` constant
- `github_create_user_migration.go:25–30` — sole call site
- `options.go:66–76, 178–179, 196–197` — flag definitions and config population
- `config.go:17–18` — `githubCreateUserMigrationRetry bool`, `githubCreateUserMigrationRetryMax int`
- `user_migration_test.go:33–103` — tests for exhaustion and fail-once-succeed

---

## Important Decisions

**Total attempts = 1 + maxNumRetries** (`user_data.go:52–54`): default is 6 calls total (1 initial + 5 retries). The variable name "max retries" is accurate but the arithmetic is not commented.

**No backoff** (`user_data.go:66–76`): retries are immediate with no sleep. Acceptable for rare transient failures; problematic for rate-limited endpoints.

**All errors retried** (`user_data.go:68`): no HTTP status filtering. Auth failures, bad requests, and quota errors are all retried pointlessly.

**Migration flags CLI-only** (`options.go:176`): retry settings cannot be persisted in `gitbackup.yml`. Intentional design to prevent accidental re-triggering on scheduled config-file-driven runs.

---

## Gotchas & Learnings

- **Asymmetry with org migration**: `createGithubOrgMigration` (`user_data.go:80–94`) has no retry and also lacks the `resp != nil` nil-guard that the user migration path has. Org migration is more fragile.
- **`ioutil.ReadAll` deprecated** at `user_data.go:72` — should be `io.ReadAll`.
- **`errResponse` body is read but not parsed**: the infrastructure for error-type filtering is already half-present; HTTP status could be inspected from `resp.StatusCode` without further dependencies.
- **`log.Fatalf` at call site** (`github_create_user_migration.go:29`): once retries are exhausted the process terminates; there is no recovery path.

---

*This context file was created retrospectively by analyzing existing code.*
