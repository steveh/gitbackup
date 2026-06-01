# GitHub Migration Creation Retry - Implementation Plan (Retrospective)

**Status:** Implemented (Documented Retrospectively)
**Originally Implemented:** Unknown
**Documented:** 2026-05-31
**Last Updated:** 2026-05-31

---

## Executive Summary

A configurable retry wrapper around the `StartUserMigration` GitHub API call. When enabled (default), `createGithubUserMigration` attempts the call up to `1 + maxNumRetries` times (default 6 total), logging each failure and exiting early on first success. There is no backoff between attempts, and all error types are treated identically.

**Note:** This is a retrospective implementation plan created by analyzing the existing codebase. The feature has already been implemented.

---

## Goals

### Primary Goals
- Tolerate transient GitHub API failures during migration creation without requiring the user to manually re-run the command.

### Success Criteria
- [x] Retry enabled by default (`--github.createUserMigrationRetry=true`)
- [x] Default retry count of 5 (`defaultMaxUserMigrationRetry = 5`)
- [x] Early exit on first success
- [x] All attempts logged with attempt number
- [x] Tests covering exhaustion and fail-once-then-succeed
- [ ] Backoff/sleep between retries
- [ ] Error-type filtering (retry only on transient errors)
- [ ] Test for `retry=false` single-attempt path
- [ ] Equivalent retry for org migration

---

## Current Architecture

### Key Components

| File | Role |
|---|---|
| `main.go:15` | `defaultMaxUserMigrationRetry = 5` constant |
| `user_data.go:49–78` | Retry loop inside `createGithubUserMigration` |
| `github_create_user_migration.go:25–30` | Sole call site; passes config fields |
| `options.go:66–76, 178–179, 196–197` | CLI flag definitions and config population |
| `config.go:17–18` | `githubCreateUserMigrationRetry bool`, `githubCreateUserMigrationRetryMax int` |
| `user_migration_test.go:33–103` | Two tests covering retry exhaustion and partial failure |

### Data Flow

```
CLI flags --github.createUserMigrationRetry (bool, default true)
          --github.createUserMigrationRetryMax (int, default 5)
    → options.go buildConfig → config.githubCreateUserMigrationRetry/Max
    → github_create_user_migration.go:25 calls createGithubUserMigration(client, repos, retry, maxNumRetries)
        → user_data.go:49–78 retry loop:
            numAttempts = 1; if retry { numAttempts += maxNumRetries }
            for i := 1..numAttempts:
                m, resp, err = StartUserMigration(...)
                if err == nil { return m, nil }   ← early exit
                log.Printf("Attempt #%d: Error ...", i, errBody)
            return m, err                          ← exhausted
    → on error: github_create_user_migration.go:29 log.Fatalf (process exits)
```

**Total API calls:** `1 + maxNumRetries` = 6 by default. No delay between attempts.

### Integration Points

- `createGithubUserMigration` is the only function with retry; `createGithubOrgMigration` (`user_data.go:80–94`) has no equivalent.
- On exhaustion the call site uses `log.Fatalf`, so all retries failing terminates the process.
- Migration flags are CLI-only; config file cannot set retry behaviour (`options.go:176`).

---

## Implementation Details

### Phase 1: Core Functionality (COMPLETED)

- `numAttempts` calculated once before the loop: `1` when disabled, `1 + maxNumRetries` when enabled.
- Loop iterates `i` from 1 to `numAttempts` inclusive.
- Error response body is read with `ioutil.ReadAll` and logged for each failed attempt.
- First successful response exits immediately via `return m, nil`.

### Phase 2: Enhancements (COMPLETED)

- `--github.createUserMigrationRetryMax` flag added so users can tune the retry count without recompiling.
- Default constant `defaultMaxUserMigrationRetry` centralised in `main.go:15`.

### Phase 3: Potential Improvements (NOT STARTED)

- Add sleep/exponential backoff between attempts.
- Filter retries by error type (HTTP status code).
- Extend retry to `createGithubOrgMigration`.
- Replace deprecated `ioutil.ReadAll` with `io.ReadAll`.

---

## Key Technical Decisions

### Decision 1: Total Attempts = 1 + maxNumRetries
**Context:** The variable is named "max retries" not "max attempts".
**Implementation:** `user_data.go:52–54` — `numAttempts = 1; if retry { numAttempts += maxNumRetries }`. With default 5 retries: 6 total calls.
**Trade-offs:** Semantically correct (5 retries after the initial attempt) but easy to misread as "5 total". No comment explains the arithmetic.

### Decision 2: No Backoff
**Context:** Simplicity; the retry was likely added to handle brief transient failures.
**Implementation:** Loop body has no `time.Sleep` call.
**Trade-offs:** Six consecutive calls to a rate-limited endpoint will consume quota rapidly. GitHub's migration API is not high-throughput; this is low-risk in practice, but wrong for a general retry pattern.

### Decision 3: Retry All Errors
**Context:** Simplest implementation; avoids needing to parse the GitHub error response.
**Implementation:** `if err == nil { return }` — any non-nil error loops.
**Trade-offs:** Auth failures, malformed requests, and quota-exhausted errors are all retried pointlessly. The error response body is available (already read into `errResponse`) but not inspected for status code.

### Decision 4: Migration Flags are CLI-Only
**Context:** Migration operations are imperative one-shots; persisting them in a config file risks accidental re-triggering on scheduled runs.
**Implementation:** `options.go:176` bypasses config-file merge for all migration flags.
**Trade-offs:** Cannot pre-configure preferred retry count in `gitbackup.yml`.

---

## Current State

### What's Working
- Retries are correctly counted and logged.
- Early exit on success works.
- Default of 5 retries covers most transient GitHub API hiccups.
- Two tests verify the main paths.

### Known Issues
- No delay between retries — rate-limited endpoints will be hammered.
- All error types retried — 4xx errors are retried pointlessly.
- `ioutil.ReadAll` at `user_data.go:72` is deprecated.
- No retry for org migration (`user_data.go:80–94`); asymmetric resilience.

### Technical Debt
- `resp` nil-check is correct in the user migration path (`user_data.go:71`) but absent in the org migration path (`user_data.go:88`), which can panic.
- No test for `retry=false` single-attempt path.
- No test verifying the returned error value after exhaustion.

---

## Future Enhancements

### High Priority
- [ ] Add `time.Sleep` (fixed or exponential backoff) between retry attempts (`user_data.go:74–75`)
- [ ] Filter retries by HTTP status: retry on 5xx/429, fail fast on 4xx

### Medium Priority
- [ ] Replace `ioutil.ReadAll` with `io.ReadAll` at `user_data.go:72` (and `user_data.go:90` in org path)
- [ ] Add retry to `createGithubOrgMigration` for symmetry
- [ ] Add test for `retry=false`: assert only 1 API call is made

### Low Priority / Nice to Have
- [ ] Document CLI-only migration flag policy in `--help` usage strings
- [ ] Add `--github.createUserMigrationRetryDelay` flag to make backoff duration configurable

---

## Testing

### Current Coverage
`user_migration_test.go:33–103`:
- `TestCreateGitHubUserMigrationRetryMax` (line 33–60): always-502 mock; asserts `requestCounter.cnt == defaultMaxUserMigrationRetry + 1` (6 calls).
- `TestCreateGitHubUserMigrationFailOnceThenSucceed` (line 62–104): fail-once mock; asserts 2 calls and correct returned migration.

### Testing Gaps
- `retry=false` path (should make exactly 1 call regardless of errors).
- `maxNumRetries=0` edge case (should make exactly 1 call).
- Error value returned after exhaustion is correct.
- Retry does not apply when `StartUserMigration` succeeds on first attempt (trivial but unverified by name).

---

## Documentation

### Current Documentation
Only the `--help` usage strings: `"Create user migration"` / `"Number of retries for creating user migration"`.

### Documentation Needs
- README: note that retry is enabled by default and how to disable it.
- Note that migration flags are CLI-only and cannot be set in `gitbackup.yml`.

---

## Dependencies

### External Dependencies
- `github.com/google/go-github/v34` — `Migrations.StartUserMigration`
- `github.com/migueleliasweb/go-github-mock` — used in tests to mock the endpoint

### Internal Dependencies
- `main.go:15` — `defaultMaxUserMigrationRetry` constant
- `options.go` / `config.go` — flag and config plumbing
- `github_create_user_migration.go` — sole call site

---

## Notes

**Discovered Information:**
- The `numAttempts = 1 + maxNumRetries` arithmetic means "retries" is correct English: the initial attempt plus up to N more.
- `errResponse` body is read and logged but never inspected for HTTP status — the infrastructure for error-selective retry is already half-present.
- The org migration path (`user_data.go:80–94`) lacks both retry and the `resp != nil` nil-guard, making it more fragile than the user migration path.

**Retrospective Assessment:**
- The retry implementation is minimal but effective for its stated purpose (transient network glitches).
- Adding backoff and error-type filtering would make it production-grade with ~10 lines of change.

---

*This retrospective plan was created by analyzing existing code. Use `/start-feature github-migration-creation-retry` to begin making improvements.*
