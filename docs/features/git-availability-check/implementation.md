# Git Availability Check - Implementation Plan (Retrospective)

**Status:** Implemented (Documented Retrospectively)
**Originally Implemented:** Unknown
**Documented:** 2026-05-31
**Last Updated:** 2026-05-31

---

## Executive Summary

Before launching any clone operation, `gitbackup` calls `checkGitAvailability` (`backup.go:22–29`) to verify that the `git` binary is on `PATH` using `exec.LookPath`. If `git` is absent, execution stops immediately with a user-facing error message that includes an install hint. A package-level `lookPath` function variable is used instead of calling `exec.LookPath` directly, enabling deterministic unit tests without mocking the OS.

**Note:** This is a retrospective implementation plan created by analysing the existing codebase. The feature has already been implemented.

---

## Goals

### Primary Goals

- Fail fast with a clear error message when `git` is not installed, before any API calls or goroutines are started.
- Keep the check testable without spawning real subprocesses.

### Success Criteria

- [x] `checkGitAvailability` returns an error if `git` is not on PATH
- [x] Error message includes the string `"git command not found in PATH"` and an install hint
- [x] `lookPath` is injectable for testing
- [x] `handleGitRepositoryClone` returns early on failure — no goroutines spawned, no API calls made
- [x] Unit tests cover both the "found" and "not found" paths
- [ ] Test verifies full error message, not just prefix
- [ ] Test stubs reference `gitCommand` variable rather than hard-coding `"git"`
- [ ] Integration path (`handleGitRepositoryClone` + mocked `lookPath`) covered by test

---

## Current Architecture

### Key Components

| File | Role |
|---|---|
| `backup.go:1` | Package-level `lookPath` var (function type `func(string) (string, error)`) |
| `backup.go:22–29` | `checkGitAvailability()` — calls `lookPath(gitCommand)`, wraps error |
| `git_repository_clone.go:12–15` | `handleGitRepositoryClone` — calls `checkGitAvailability` as first step, returns error on failure |
| `backup_test.go:248–280` | `TestCheckGitAvailability` — stubs `lookPath` with a closure |

### Data Flow

```
main.go:52
  └─ handleGitRepositoryClone(client, c)     [git_repository_clone.go:10]
       └─ checkGitAvailability()             [backup.go:23]
            └─ lookPath(gitCommand)          [backup.go:24]
                 ├─ success → return nil     (clone proceeds)
                 └─ failure → return error   (caller returns, CLI prints error, exits non-zero)
```

### Integration Points

- Called exclusively from `handleGitRepositoryClone` before `getRepositories`, before semaphore acquisition, before any network activity.
- `lookPath` defaults to `exec.LookPath` at package init time (`backup.go`).
- Tests replace `lookPath` directly and restore it via `defer`.

---

## Implementation Details

### Phase 1: Core Functionality (COMPLETED)

`backup.go`:
- `gitCommand = "git"` — package-level constant string for the binary name
- `lookPath = exec.LookPath` — default assignment; replaced in tests
- `checkGitAvailability()` calls `lookPath(gitCommand)`, discards the resolved path (`_`), and on error returns `fmt.Errorf("git command not found in PATH: ...")` with an install hint

`git_repository_clone.go:12–15`:
```go
if err := checkGitAvailability(); err != nil {
    return err
}
```

### Phase 2: Enhancements (COMPLETED)

None beyond Phase 1.

### Phase 3: Potential Improvements (NOT STARTED)

See Future Enhancements below.

---

## Key Technical Decisions

### Decision 1: Package-Level Function Variable for Testability
**Context:** `exec.LookPath` cannot be mocked without a wrapper.
**Implementation:** `var lookPath = exec.LookPath` (`backup.go`), replaced in tests by direct assignment.
**Trade-offs:** Simple and idiomatic for this era of Go; test save/restore is manual and unsafe if a test panics before defer runs. A struct-based DI would be safer but adds boilerplate.

### Decision 2: Resolved Path Discarded
**Context:** `checkGitAvailability` verifies presence only; it does not need the resolved path.
**Implementation:** `_, err := lookPath(gitCommand)` — path is `_`.
**Trade-offs:** Means the availability check and the actual `exec.Command("git", ...)` calls in `backup.go` use the same `gitCommand` string, so if `git` is found via a PATH alias but the real binary is elsewhere, both calls should resolve consistently. However, the resolved absolute path is never stored, so future code cannot use it to pin the binary.

---

## Current State

### What's Working

- Pre-flight check correctly prevents any API or filesystem activity when `git` is absent
- User sees a clear actionable error message
- Unit tests cover both success and failure paths

### Known Issues

None that affect runtime behaviour.

### Technical Debt

1. **Partial error message assertion** (`backup_test.go:276–278`): only the prefix `"git command not found in PATH"` is checked; edits to the install hint URL go undetected.
2. **Test stubs hard-code `"git"`** instead of referencing `gitCommand` variable (`backup_test.go:257`).
3. **No integration test** for the `handleGitRepositoryClone` early-return path with a bad `lookPath`.
4. **Resolved binary path is discarded** — future callers cannot use it to pin which `git` binary is executed.

---

## Future Enhancements

### High Priority

- [ ] Strengthen test assertion to cover the full error message string, not just the prefix

### Medium Priority

- [ ] Reference `gitCommand` in the test stub rather than the string literal `"git"`
- [ ] Add a test for `handleGitRepositoryClone` that mocks `lookPath` to return an error and asserts early return

### Low Priority / Nice to Have

- [ ] Store resolved binary path and pass it to subsequent `exec.Command` calls to pin the binary

---

## Testing

### Current Coverage

- `backup_test.go:248–280`: `TestCheckGitAvailability` with two subtests — git found and git not found.

### Testing Gaps

- Full error message content not asserted.
- `gitCommand` variable not referenced in stub.
- No test for the integration path through `handleGitRepositoryClone`.

---

## Documentation

### Current Documentation

- Not documented in README.

### Documentation Needs

- None required; this is an internal pre-flight check transparent to users who have `git` installed.

---

## Dependencies

### External Dependencies

- `os/exec` — `exec.LookPath` (default value of `lookPath`)

### Internal Dependencies

- `git-repository-clone-backup` — `handleGitRepositoryClone` is the sole caller

---

## Notes

**Discovered Information:**
- `checkGitAvailability` is only called from the clone path; the GitHub migration path (`handleGithubCreateUserMigration`) does not check for `git` availability, which is consistent since migrations do not invoke `git`.
- The `execCommand` variable in `backup.go` follows the same injectable pattern as `lookPath`, used to mock `exec.Command` in clone tests.

**Retrospective Assessment:**
- The feature is minimal, correct, and well-tested for its core paths.
- The only meaningful gap is test completeness (message content, variable reference, integration path).

---

*This retrospective plan was created by analysing existing code. Use `/start-feature git-availability-check` to begin making improvements.*
