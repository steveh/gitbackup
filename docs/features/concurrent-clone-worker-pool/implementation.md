# Concurrent Clone Worker Pool - Implementation Plan (Retrospective)

**Status:** Implemented (Documented Retrospectively)
**Originally Implemented:** Unknown
**Documented:** 2026-05-31
**Last Updated:** 2026-05-31

---

## Executive Summary

Bounds the number of concurrent git clone and update operations using a buffered channel as a counting semaphore. Prevents resource exhaustion and API rate-limit breaches when backing up large accounts with many repositories.

**Note:** This is a retrospective implementation plan created by analysing the existing codebase. The feature has already been implemented.

---

## Goals

### Primary Goals
- Limit parallel git invocations to a configurable maximum to avoid OOM, file-descriptor exhaustion, and rate-limiting.
- Ensure all goroutines complete before the process exits.

### Success Criteria
- [x] Semaphore channel caps inflight workers at `MaxConcurrentClones`
- [x] `sync.WaitGroup` prevents early return while workers are active
- [x] Per-worker errors are logged
- [ ] Limit is user-configurable (flag or config file)
- [ ] Worker errors propagate to exit code

---

## Current Architecture

### Key Components

| File | Lines | Role |
|---|---|---|
| `main.go` | 13 | `MaxConcurrentClones = 20` — compile-time constant |
| `git_repository_clone.go` | 18–19 | `sync.WaitGroup` declaration + `defer wg.Wait()` |
| `git_repository_clone.go` | 25 | Semaphore channel: `make(chan bool, 20)` |
| `git_repository_clone.go` | 50–59 | Dispatch loop: acquire token → `wg.Add(1)` → goroutine → release token |
| `backup.go` | 33–34 | `backUp` accepts `*sync.WaitGroup`, calls `defer wg.Done()` |

### Data Flow

```
handleGitRepositoryClone()
  ├── getRepositories() — serial, blocking; all repos fetched before any goroutine starts
  ├── tokens := make(chan bool, 20)  ← semaphore
  └── for each repo:
        tokens <- true      ← ACQUIRE (blocks when 20 workers active)
        wg.Add(1)
        go func() {
          backUp(...)        ← git clone / pull
          <-tokens           ← RELEASE
        }()
      defer wg.Wait()       ← drain all goroutines on return
```

### Integration Points

- `main.go:52` — sole call site of `handleGitRepositoryClone`; reached only in non-migration mode
- `repositories.go` — `getRepositories` completes fully before the dispatch loop starts
- `backup.go` — `backUp` performs the actual git operation; holds no knowledge of the semaphore
- Package-level globals (`useHTTPSClone`, `gitHostToken`, etc.) are written in `handleGitRepositoryClone` before any goroutine reads them — currently safe, but fragile

---

## Implementation Details

### Phase 1: Core Functionality (COMPLETED)

Buffered channel of capacity `MaxConcurrentClones` used as a counting semaphore. Main goroutine blocks on send (`tokens <- true`) when all slots are occupied; worker goroutine releases on receive (`<-tokens`) after the git operation completes.

### Phase 2: Enhancements (COMPLETED)

`sync.WaitGroup` added to ensure `handleGitRepositoryClone` does not return until all in-flight workers finish, preventing orphaned goroutines.

### Phase 3: Potential Improvements (NOT STARTED)

- Expose `MaxConcurrentClones` as a CLI flag and/or YAML config key
- Propagate worker errors to the return value so callers and the OS exit code reflect partial failures
- Replace package-level globals with explicit function parameters to make the data flow race-safe under future refactors

---

## Key Technical Decisions

### Decision 1: Buffered Channel as Counting Semaphore

**Context:** Standard Go idiom; no external dependency required.  
**Implementation:** `tokens := make(chan bool, 20)` at `git_repository_clone.go:25`; send to acquire, receive to release.  
**Trade-offs:** Simple and idiomatic; capacity is a single integer at construction time. Downside: capacity is fixed at construction — changing it at runtime requires reconstructing the channel.

### Decision 2: `wg.Add(1)` After Token Acquisition

**Context:** If `wg.Add` were called inside the goroutine, a race between `wg.Wait()` and `wg.Add` could cause early return before the goroutine registered.  
**Implementation:** `wg.Add(1)` at `git_repository_clone.go:52`, before `go func()`.  
**Trade-offs:** Correct ordering; `wg.Add` and goroutine launch are in the main goroutine, serialised.

---

## Current State

### What's Working
- Semaphore correctly limits concurrent git invocations
- WaitGroup prevents premature function return
- Per-worker errors are logged

### Known Issues
- `handleGitRepositoryClone` always returns `nil` even when workers fail (`git_repository_clone.go:55–56`); exit code is always 0 on clone errors
- `log.Fatalf` inside `cloneNewRepo` (`backup.go:88`) calls `os.Exit(1)` directly, bypassing `wg.Done()` — would deadlock `wg.Wait()` if hit inside a goroutine (rare in practice; URLs come from the git host API)

### Technical Debt
- `MaxConcurrentClones = 20` is a compile-time constant (`main.go:13`); not overridable without recompiling
- Semaphore capacity is hardcoded as the literal `20` at `git_repository_clone.go:25` rather than referencing `MaxConcurrentClones` — the constant and the channel capacity can drift
- No tests for `handleGitRepositoryClone`, the dispatch loop, semaphore behaviour, or WaitGroup coordination

---

## Future Enhancements

### High Priority
- [ ] Reference `MaxConcurrentClones` when creating the semaphore channel (fix drift between constant and channel capacity)
- [ ] Propagate worker errors: collect them and return a non-nil error (or set exit code 1) when any clone fails

### Medium Priority
- [ ] Expose `MaxConcurrentClones` as a `--max-concurrent-clones` CLI flag and `maxConcurrentClones` YAML config key
- [ ] Replace `log.Fatalf` in `cloneNewRepo` with a returned error to avoid skipping `wg.Done()` and deadlocking

### Low Priority / Nice to Have
- [ ] Add tests for `handleGitRepositoryClone`: verify at-most-N concurrency and clean drain on completion
- [ ] Replace package-level globals with explicit parameters passed to `backUp`

---

## Testing

### Current Coverage
`backup_test.go` covers `backUp`, `updateExistingRepo`, `cloneNewRepo`, and `setupBackupDir` via injected `execCommand` fakes. None of these tests exercise the semaphore or WaitGroup.

### Testing Gaps
- No test verifies that at most 20 goroutines run concurrently
- No test verifies `wg.Wait()` prevents early return
- No test covers the `log.Fatalf` / deadlock risk path

---

## Dependencies

### External Dependencies
None — uses only `sync` from the Go standard library.

### Internal Dependencies
- `main.go` — `MaxConcurrentClones` constant
- `backup.go` — `backUp` function (performs the git operation and calls `wg.Done()`)
- `repositories.go` — `getRepositories` (supplies the repo list)

---

## Notes

**Discovered Information:**
- The semaphore channel capacity (`20`) is duplicated from `MaxConcurrentClones` as a literal rather than referencing the constant — a latent inconsistency bug
- Package-level globals are safe only because all writes precede goroutine spawning; this ordering is not enforced by the type system

**Retrospective Assessment:**
- The core concurrency pattern is correct and idiomatic
- The missing error propagation and hardcoded limit are the most impactful gaps

---

*This retrospective plan was created by analysing existing code. Use `/start-feature concurrent-clone-worker-pool` to begin making improvements.*
