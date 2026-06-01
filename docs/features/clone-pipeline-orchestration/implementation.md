# Clone Pipeline Orchestration - Implementation Plan (Retrospective)

**Status:** Implemented (Documented Retrospectively)
**Originally Implemented:** Unknown
**Documented:** 2026-05-31
**Last Updated:** 2026-05-31

---

## Executive Summary

`handleGitRepositoryClone` (`git_repository_clone.go:10–62`) is the top-level orchestrator for the git backup operation. It sequences five discrete setup steps — git availability check, global config injection, username resolution, repository listing, concurrent worker pool initialisation — then dispatches each repository to a goroutine bounded by a semaphore channel. It is the only non-migration code path wired to `main.go`'s root CLI action.

**Note:** This is a retrospective implementation plan created by analysing the existing codebase. The feature has already been implemented.

---

## Goals

### Primary Goals

- Gate the backup run on git being present on PATH.
- Resolve the authenticated username once for use in HTTPS clone URL injection.
- Fetch the full repository list from the selected service.
- Dispatch per-repository backup work concurrently, bounded to `MaxConcurrentClones`.
- Allow individual clone/update failures without aborting the full run.

### Success Criteria

- [x] `checkGitAvailability` called before any other work
- [x] `getUsername` called to populate `gitHostUsername`
- [x] `getRepositories` called to enumerate repos across all four services
- [x] Concurrent dispatch bounded by semaphore channel
- [x] Per-repo errors logged and discarded (non-fatal continuation)
- [ ] Per-repo errors reflected in process exit code
- [ ] `getUsername` called conditionally (only when HTTPS cloning is in use)
- [ ] `MaxConcurrentClones` user-configurable via flag or config file
- [ ] Unit tests for `handleGitRepositoryClone`

---

## Current Architecture

### Key Components

| File | Lines | Role |
|---|---|---|
| `git_repository_clone.go` | 10–62 | Entire orchestration pipeline |
| `main.go` | 35–54 | CLI action caller; defines `MaxConcurrentClones = 20` |
| `backup.go` | 22–29, 33–47 | `checkGitAvailability`, `backUp` (per-repo leaf) |
| `repositories.go` | 40–81 | `getRepositories` service dispatcher |
| `helpers.go` | 14–54 | `getUsername` per-service resolver |

### Data Flow

```
main() → buildConfig → validateConfig → newClient
       → handleGitRepositoryClone(client, appConfig)
            ├─ checkGitAvailability()
            ├─ write globals: useHTTPSClone, ignorePrivate
            ├─ getUsername(client, service) → gitHostUsername (global)
            ├─ getRepositories(client, service, ...) → []Repository
            └─ for each repo:
                 acquire semaphore token
                 go backUp(backupDir, repo, bare, &wg)
                   ├─ getRepoDir → path
                   ├─ exists: updateExistingRepo (pull / remote update --prune)
                   └─ absent: cloneNewRepo (git clone [--mirror])
                 release semaphore token
```

### Integration Points

| Integrated Feature | Integration point |
|---|---|
| `git-availability-check` | First call: `checkGitAvailability()` |
| `concurrent-clone-worker-pool` | Semaphore + `MaxConcurrentClones` |
| `authenticated-username-api-lookup` | `getUsername(client, service)` |
| `cross-service-repository-listing` | `getRepositories(...)` |
| `ssh-https-clone-url-selection` | Sets `useHTTPSClone` global |
| `private-repo-filtering` | Sets `ignorePrivate` global |
| `existing-repo-update-strategy` | Via `backUp` → `updateExistingRepo` |
| `repo-namespace-directory-layout` | Via `backUp` → `getRepoDir` |
| `backup-error-non-fatal-continuation` | Per-repo errors logged+discarded |
| `service-client-dispatch` | `client any` from `newClient` |
| `yaml-config-file` / `config-file-cli-flag-override-precedence` | `appConfig` from `buildConfig` |

---

## Implementation Details

### Phase 1: Core Functionality (COMPLETED)

`handleGitRepositoryClone` checks git availability, sets package globals for HTTPS/private-repo flags, resolves the authenticated username, fetches all repositories, and launches one goroutine per repository guarded by a semaphore channel. `defer wg.Wait()` at the top of the function ensures all goroutines complete before the function returns.

### Phase 2: Error Propagation Shim (COMPLETED, partial)

Pre-dispatch failures (git absent, no repos found) return an `error` that propagates to `cli.App` and results in a non-zero exit. Per-repo failures from `backUp` do not: they are logged and discarded at `git_repository_clone.go:55–57`. The process exits 0 regardless of how many clone/update operations fail.

### Phase 3: Potential Improvements (NOT STARTED)

See Future Enhancements below.

---

## Key Technical Decisions

### Decision 1: Package-global variables as inter-function communication

**Context:** `useHTTPSClone`, `ignorePrivate`, and `gitHostUsername` are written by `handleGitRepositoryClone` and read in `backup.go` and `helpers.go` without passing them as parameters.

**Implementation:** `git_repository_clone.go:22–26` writes three package-level pointers/strings. `backup.go:77,83,90` reads them at clone time.

**Trade-offs:** Avoids changing multiple call sites but makes the function non-reentrant, prevents concurrent test execution, and creates invisible coupling between the orchestrator and the leaf functions.

### Decision 2: Semaphore via buffered channel

**Context:** Bounds concurrent git subprocess spawning.

**Implementation:** `tokens := make(chan bool, MaxConcurrentClones)` with send-before-launch and receive-after-complete inside each goroutine.

**Trade-offs:** Simple and idiomatic Go, but `MaxConcurrentClones = 20` is a package constant not exposed to users.

### Decision 3: `defer wg.Wait()` at function entry

**Context:** Ensures all clone goroutines complete before `handleGitRepositoryClone` returns to `main.go`.

**Implementation:** `defer wg.Wait()` at `git_repository_clone.go:19`.

**Trade-offs:** Correct behaviour, but the return value is only the pre-dispatch error; per-repo results are inaccessible to callers.

---

## Current State

### What's Working

- Git availability gate prevents confusing errors downstream.
- Concurrent dispatch with semaphore prevents resource exhaustion.
- Pre-dispatch errors (no git, no repos) propagate to a non-zero exit.
- Per-repo errors do not abort the entire run (non-fatal continuation).

### Known Issues

1. **Per-repo errors swallowed; exit code always 0** (`git_repository_clone.go:55–57`). Cron operators have no signal when every clone fails.
2. **Username guard condition is inverted** (`line 28`): `len(gitHostUsername) == 0 && c.ignorePrivate && c.useHTTPSClone`. The guard fires when private repos are being ignored AND HTTPS is in use — the case where a username is least necessary. The intended guard would fire when username is empty AND HTTPS is requested AND private repos are NOT being ignored.
3. **`getUsername` called unconditionally** (`line 26`). One live API round-trip per run even when SSH cloning is in use.

### Technical Debt

- Package-level globals make `handleGitRepositoryClone` non-reentrant and untestable in parallel.
- `log.Fatalf` inside `getUsername` (`helpers.go:24,31,38,46`) bypasses the `error` return path and prevents unit testing of the caller.
- `MaxConcurrentClones = 20` is not user-configurable.
- Zero direct test coverage for `handleGitRepositoryClone`.

---

## Future Enhancements

### High Priority

- [ ] Fix inverted username guard condition (`git_repository_clone.go:28`)
- [ ] Propagate per-repo failures to exit code (count failures; exit non-zero if any)
- [ ] Guard `getUsername` call behind `c.useHTTPSClone` check to avoid unnecessary API round-trip

### Medium Priority

- [ ] Replace package globals with a context/config struct passed by value to `backUp` and sub-functions
- [ ] Expose `MaxConcurrentClones` as a config file key and CLI flag
- [ ] Replace `log.Fatalf` in `getUsername` with `return "", error`

### Low Priority / Nice to Have

- [ ] Unit tests for `handleGitRepositoryClone` using mock client and fake `execCommand`/`lookPath`
- [ ] Integration test covering the full clone pipeline with a local bare git server

---

## Testing

### Current Coverage

- `checkGitAvailability` — covered by `backup_test.go:248–280`
- `backUp` (clone/update leaf) — covered by `backup_test.go:39–103`
- `getRepositories` — covered indirectly by `repositories_test.go`
- `handleGitRepositoryClone` itself — **no coverage**

### Testing Gaps

- No test for the git-unavailable early-return path.
- No test for the username guard condition.
- No test for the empty-repository-list early-return.
- No test for concurrency behaviour (semaphore acquisition and goroutine dispatch).
- No test confirming per-repo errors do not affect the return value.

---

## Documentation

### Current Documentation

- README mentions the `gitbackup` command and its flags.
- No inline Go documentation (godoc comments) on `handleGitRepositoryClone`.

### Documentation Needs

- Godoc comment on `handleGitRepositoryClone` describing the pipeline steps and error behaviour.
- README note clarifying that per-clone failures are non-fatal and logged but do not affect exit code.

---

## Dependencies

### External Dependencies

- `os/exec` (via `execCommand` in `backup.go`) — spawns `git` subprocesses
- `sync` — `WaitGroup` for goroutine coordination
- `urfave/cli/v2` — `appConfig` is derived from the CLI context

### Internal Dependencies

- `git-availability-check` — `checkGitAvailability`
- `authenticated-username-api-lookup` — `getUsername`
- `cross-service-repository-listing` — `getRepositories`
- `concurrent-clone-worker-pool` — semaphore pattern + `MaxConcurrentClones`
- `backup-error-non-fatal-continuation` — per-repo error discard behaviour
- `existing-repo-update-strategy` — `updateExistingRepo`
- `repo-namespace-directory-layout` — `getRepoDir`
- `ssh-https-clone-url-selection` — `useHTTPSClone` global
- `yaml-config-file` / `config-file-cli-flag-override-precedence` — full `appConfig`

---

## Notes

**Discovered Information:**
- `handleGitRepositoryClone` is the single non-migration handler in the codebase; the entire clone-backup user journey flows through it.
- The inverted username guard (`line 28`) has been present since the function was introduced and has not caused visible breakage because most users either use SSH (username not needed) or have a valid token (username always returned).
- The global-variable pattern is a deliberate simplification from the project's early days; the `global-command-exec-injection` feature documents the same approach for test faking.

**Retrospective Assessment:**
- The orchestration logic itself is correct and production-stable.
- The two highest-impact gaps are the inverted guard and the silent per-repo failure mode.
- Refactoring globals to parameters would require touching `backup.go`, `helpers.go`, and `user_data.go` — non-trivial but well-scoped.

---

*This retrospective plan was created by analysing existing code. Use `/start-feature clone-pipeline-orchestration` to begin making improvements.*
