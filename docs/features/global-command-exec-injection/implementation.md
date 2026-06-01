# Global Command Exec Injection - Implementation Plan (Retrospective)

**Status:** Implemented (Documented Retrospectively)
**Originally Implemented:** Unknown
**Documented:** 2026-05-31
**Last Updated:** 2026-05-31

---

## Executive Summary

Five package-level function variables in `backup.go` wrap `exec.Command`, the filesystem, the git binary name, the home-directory resolver, and `exec.LookPath`. These vars default to real production implementations and can be overwritten in tests to substitute in-memory fakes, enabling unit tests for `backUp`, `setupBackupDir`, `checkGitAvailability`, `cloneNewRepo`, and `updateExistingRepo` without touching disk or spawning real git processes.

**Note:** This is a retrospective implementation plan created by analyzing the existing codebase. The feature has already been implemented.

---

## Goals

### Primary Goals

- Allow unit tests to substitute fake filesystem, command execution, home-dir, and path-lookup implementations without modifying production call signatures.
- Avoid requiring real git installation or writable disk in unit tests.

### Success Criteria

- [x] `execCommand`, `appFS`, `gitCommand`, `gethomeDir`, `lookPath` declared as package vars in `backup.go:16–20`
- [x] All call sites in `backup.go` use these vars instead of `exec.Command` / `os.*` / `exec.LookPath` directly
- [x] `backup_test.go` uses subprocess-pattern fakes and `afero.MemMapFs` to test clone, pull, remote-update, directory setup, and git availability
- [ ] Restore all injection vars in `defer` after each test (currently `appFS` and `gethomeDir` are not restored in some tests)
- [ ] Extend injection to other side-effectful call sites: `user_data.go` (`os.Create`, `http.Get`), `config_file.go` (`os.*`), `options.go:124` (`os.Stat`)

---

## Current Architecture

### Key Components

| File | Role |
|---|---|
| `backup.go:16–20` | Declares all five injection variables |
| `backup.go:24` | `lookPath` used in `checkGitAvailability` |
| `backup.go:38` | `appFS.Stat` used in `backUp` |
| `backup.go:65,67` | `execCommand` used in `updateExistingRepo` (pull / remote update) |
| `backup.go:95,97` | `execCommand` used in `cloneNewRepo` (clone / mirror clone) |
| `backup.go:119` | `gethomeDir` used in `setupBackupDir` |
| `backup.go:137` | `appFS.MkdirAll` used in `createBackupRootDirIfRequired` |
| `backup_test.go:15–37` | Three subprocess-pattern fakes: `fakeCloneCommand`, `fakeRemoteUpdateCommand`, `fakePullCommand` |
| `backup_test.go:39–103` | `TestBackup` / `TestBareBackup` — swap `execCommand` and `appFS` |
| `backup_test.go:141–246` | `TestSetupBackupDir` — swaps `gethomeDir` and `appFS` |
| `backup_test.go:248–281` | `TestCheckGitAvailability` — swaps `lookPath` |

### Data Flow

```
production run:
  execCommand  →  exec.Command   →  real git subprocess
  appFS        →  afero.OsFs     →  real disk
  gethomeDir   →  homedir.Dir    →  real home directory
  lookPath     →  exec.LookPath  →  real PATH scan

test run:
  execCommand  →  fakeXxxCommand  →  test binary subprocess asserting args
  appFS        →  afero.MemMapFs  →  in-memory filesystem
  gethomeDir   →  func() ("/home/fakeuser", nil)
  lookPath     →  func(s) (s, nil)  or  func(s) ("", err)
```

### Integration Points

- `git_repository_clone.go` calls `checkGitAvailability()` and `backUp()` — consumes the injection indirectly.
- No other production file references these five vars.

---

## Implementation Details

### Phase 1: Core Functionality (COMPLETED)

Five package-level vars declared in `backup.go`:

```go
var execCommand = exec.Command
var appFS       = afero.NewOsFs()
var gitCommand  = "git"
var gethomeDir  = homedir.Dir
var lookPath    = exec.LookPath
```

Every call in `backup.go` that would otherwise use `exec.Command`, `os.Stat`, `os.MkdirAll`, `homedir.Dir`, or `exec.LookPath` directly routes through one of these vars.

### Phase 2: Test Fakes (COMPLETED)

Three subprocess-pattern fakes in `backup_test.go:15–37` reinvoke the test binary itself with a specific `-test.run=TestHelperXxxProcess` flag. The helper functions check for `GO_WANT_HELPER_PROCESS=1` in the environment and, when set, assert the received `os.Args` match the expected git command, then exit 0 or 1.

Corresponding helper test functions (`TestHelperCloneProcess`, `TestHelperPullProcess`, `TestHelperRemoteUpdateProcess`) in `backup_test.go` act as the subprocess body.

`afero.NewMemMapFs()` is used for all filesystem operations in tests, avoiding real temp directories.

### Phase 3: Potential Improvements (NOT STARTED)

1. Add `defer` restores for `appFS` and `gethomeDir` in all tests that overwrite them.
2. Mark tests `t.Parallel()` only after adding proper save/restore or per-test var scoping to eliminate data-race hazard.
3. Extend `appFS` coverage to `config_file.go` filesystem calls, making config-file tests consistent with backup tests.
4. Replace subprocess-pattern fakes with an in-process `CommandRunner` interface to eliminate subprocess overhead in tests and allow pure stdout/stderr control.
5. Inject `httpClient` alongside `execCommand` to cover `downloadMigrationArchive` (`user_data.go:166`).
6. Add a test that changes `gitCommand` to verify the lookPath and execCommand call use the same string.

---

## Key Technical Decisions

### Decision 1: Package-level vars over constructor injection

**Context:** `package main` has no constructor or struct to wire dependencies through. Adding parameters to `backUp`, `cloneNewRepo`, etc. would require signature changes cascading through `git_repository_clone.go` and callers.

**Implementation:** Declare vars at package scope; tests overwrite them directly.

**Trade-offs:** Zero call-site churn; works immediately. Cost is global mutable state — tests cannot run in parallel without synchronisation.

### Decision 2: afero for filesystem abstraction

**Context:** stdlib `os.*` functions are not mockable. Hand-rolling an `Fs` interface is boilerplate.

**Implementation:** `github.com/spf13/afero` provides `Fs` interface with `OsFs` (production) and `MemMapFs` (tests).

**Trade-offs:** Adds a dependency; `afero` is well-maintained and widely used in Go CLI tools. Inconsistently applied — `config_file.go` still uses `os.*` directly.

### Decision 3: Subprocess pattern for exec.Command fakes

**Context:** `*exec.Cmd` is a concrete struct with unexported fields; it cannot be substituted with a pure interface.

**Implementation:** Fakes return a real `*exec.Cmd` that runs the current test binary with a special test-helper flag, which asserts the arguments and exits.

**Trade-offs:** Allows `CombinedOutput()` to be called naturally. Heavier than in-process fakes (spawns a subprocess per test assertion). Argument position assertions are fragile — any change to how args are passed will silently shift the indices.

---

## Current State

### What's Working

- Clone, pull, remote-update, directory creation, home-dir lookup, and git availability checks are all unit-testable without disk or real git.
- `TestSetupBackupDir` covers 12 service/URL combinations via table-driven tests using the memory FS.
- `TestCheckGitAvailability` covers both the found and not-found paths for `lookPath`.

### Known Issues

- `appFS` is not restored in `TestBackup`, `TestBareBackup`, or `TestSetupBackupDir`; any test running after them in the same binary gets a memory FS instead of `OsFs`.
- `gethomeDir` is not restored in `TestSetupBackupDir`.
- The four globals in `main.go:17–20` (`ignorePrivate`, `useHTTPSClone`, `gitHostToken`, `gitHostUsername`) are bare package vars consumed by `cloneNewRepo` but not in the injection pattern — the HTTPS credential-injection path in `cloneNewRepo:83–90` is not tested.

### Technical Debt

- Inconsistent coverage: `config_file.go`, `user_data.go`, and `options.go:124` perform side-effectful OS calls outside the `appFS`/`execCommand` pattern.
- Subprocess-based fakes assert argument positions by integer index — brittle if argument layout changes.
- No `t.Parallel()` safety; data races are latent if parallelism is ever added.
- `gitCommand` string var is never tested as injectable.

---

## Future Enhancements

### High Priority

- [ ] Add `defer` restores for `appFS` and `gethomeDir` in all tests that overwrite them (`backup_test.go:39–103`, `141–246`)
- [ ] Test the HTTPS credential-injection branch in `cloneNewRepo` by setting the bare globals in a controlled way (or migrating them into the injection pattern)

### Medium Priority

- [ ] Introduce a `CommandRunner` interface to replace the subprocess-pattern fakes with pure in-process stubs
- [ ] Extend `appFS` to `config_file.go` for consistent filesystem testability
- [ ] Inject an `httpClient` variable to cover `downloadMigrationArchive`

### Low Priority / Nice to Have

- [ ] Add a test that modifies `gitCommand` to verify it threads through both `lookPath` and `execCommand`
- [ ] Add `t.Parallel()` after isolation is fixed

---

## Testing

### Current Coverage

- `TestBackup`: clone path (new repo), pull path (existing non-bare repo)
- `TestBareBackup`: mirror-clone path (new repo), remote-update path (existing bare repo)
- `TestSetupBackupDir`: 12 table cases covering service names and custom URLs, home-dir injection
- `TestCheckGitAvailability`: git found, git not found

### Testing Gaps

- HTTPS credential-injection branch in `cloneNewRepo` (`backup.go:83–90`)
- `gitCommand` var injection
- `appFS` restore / isolation across tests
- Migration download path (`user_data.go:163–180`)
- Config file filesystem ops (`config_file.go`)

---

## Documentation

### Current Documentation

None beyond inline comments.

### Documentation Needs

- README note on the injection pattern for contributors adding new side-effectful calls.

---

## Dependencies

### External Dependencies

- `github.com/spf13/afero` — filesystem abstraction
- `github.com/mitchellh/go-homedir` — home directory resolution
- `os/exec` (stdlib) — command execution and path lookup

### Internal Dependencies

- `backup.go` — sole owner of all five vars and all call sites
- `git_repository_clone.go` — transitive consumer via `backUp` and `checkGitAvailability`

---

## Notes

**Discovered Information:**
- All five vars are confined to `backup.go`; no other production file uses them.
- The subprocess fake pattern is the standard Go approach for testing `exec.Command`; it is correct but heavier than necessary.
- The `afero` pattern is not applied consistently — `config_file.go`, `user_data.go`, and `options.go` bypass it.

**Retrospective Assessment:**
- The injection pattern achieves its goal: the core backup loop is fully unit-testable.
- The missing `defer` restores are the most immediately actionable correctness issue.
- Extending the pattern to `config_file.go` and `user_data.go` would bring consistency but is a separate work item.

---

*This retrospective plan was created by analyzing existing code. Use `/start-feature global-command-exec-injection` to begin making improvements.*
