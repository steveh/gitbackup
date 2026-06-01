# Existing Repo Update Strategy - Implementation Plan (Retrospective)

**Status:** Implemented (Documented Retrospectively)
**Originally Implemented:** Unknown
**Documented:** 2026-05-31
**Last Updated:** 2026-05-31

---

## Executive Summary

When `backUp` discovers that a target repository directory already exists on disk, it runs a git update command rather than a fresh clone. The update command chosen depends on whether the backup is bare or non-bare: `git remote update --prune` for bare mirrors, `git pull` for non-bare working copies.

**Note:** This is a retrospective implementation plan created by analyzing the existing codebase. The feature has already been implemented.

---

## Goals

### Primary Goals

- Avoid re-cloning repositories that have already been backed up, making incremental runs fast.
- Keep bare mirror backups fully in sync with all remote refs including pruning deleted ones.
- Keep non-bare backups current on the default branch.

### Success Criteria

- [x] Existing bare repo is updated with `git remote update --prune`
- [x] Existing non-bare repo is updated with `git pull`
- [x] New repos are cloned (bare with `--mirror`, non-bare plain)
- [x] Both paths have test coverage (`TestBackup`, `TestBareBackup`)
- [ ] Non-bare update fetches all branches, not just the checked-out one
- [ ] Existing-but-corrupt directory is detected and re-cloned
- [ ] Bare/non-bare mismatch between runs is detected

---

## Current Architecture

### Key Components

| File | Lines | Role |
|---|---|---|
| `backup.go` | 61–70 | `updateExistingRepo` — selects update command based on `bare` flag |
| `backup.go` | 33–47 | `backUp` — existence check, dispatches to update vs clone |
| `backup.go` | 73–100 | `cloneNewRepo` — performs initial clone |
| `backup.go` | 50–58 | `getRepoDir` — derives target path, adds `.git` suffix for bare |
| `backup.go` | 15–20 | Injected vars (`execCommand`, `appFS`, etc.) |
| `backup_test.go` | 39–103 | `TestBackup`, `TestBareBackup` |
| `backup_test.go` | 105–139 | Subprocess validators for pull / remote-update |
| `git_repository_clone.go` | 10–62 | Sole caller of `backUp`; sets `bare`, owns concurrency |
| `config.go` | 11 | `appConfig.bare bool` |
| `options.go` | 33–48 | `--bare` CLI flag |
| `config_file.go` | 45 | `fileConfig.Bare bool \`yaml:"bare"\`` |

### Data Flow

```
main()
  └─ buildConfig → appConfig{bare: bool}
       └─ handleGitRepositoryClone(client, c)
            ├─ getRepositories → []*Repository
            └─ per repo (goroutine, semaphore):
                 backUp(backupDir, repo, bare, wg)
                      ├─ getRepoDir: bare=true → <dir>/<ns>/<name>.git
                      │              bare=false → <dir>/<ns>/<name>
                      ├─ appFS.Stat(repoDir)
                      │   exists  → updateExistingRepo(repoDir, name, bare)
                      │               bare=true  → git -C <dir> remote update --prune
                      │               bare=false → git -C <dir> pull
                      └─   absent → cloneNewRepo(repoDir, repo, bare)
                                      bare=true  → git clone --mirror <url> <dir>
                                      bare=false → git clone <url> <dir>
```

### Integration Points

- `appConfig.bare` — single source of truth; set from `--bare` CLI flag or `bare:` YAML key.
- `execCommand` (injected var, `backup.go:16`) — all git subprocess calls go through this.
- `appFS` (injected var, `backup.go:17`) — directory existence check.
- Concurrency: `handleGitRepositoryClone` runs each `backUp` in a goroutine bounded by a `MaxConcurrentClones`-sized channel semaphore (`git_repository_clone.go:25`).

---

## Implementation Details

### Phase 1: Core Functionality (COMPLETED)

`updateExistingRepo` (`backup.go:61–70`):

```go
func updateExistingRepo(repoDir string, name string, bare bool) ([]byte, error) {
    var gitPullCmd *exec.Cmd
    if bare {
        gitPullCmd = execCommand("git", "-C", repoDir, "remote", "update", "--prune")
    } else {
        gitPullCmd = execCommand("git", "-C", repoDir, "pull")
    }
    return gitPullCmd.CombinedOutput()
}
```

The `backUp` dispatcher (`backup.go:38–47`) calls it when `appFS.Stat(repoDir)` returns no error.

### Phase 2: Enhancements (COMPLETED)

- Both bare (`--mirror`) and non-bare clone paths implemented in `cloneNewRepo`.
- `getRepoDir` appends `.git` suffix for bare, none for non-bare, so the existence check naturally distinguishes them when the `bare` flag is consistent between runs.

### Phase 3: Potential Improvements (NOT STARTED)

See Future Enhancements.

---

## Key Technical Decisions

### Decision 1: Single `bare` boolean controls three behaviours

**Context:** Directory suffix, clone method, and update method are all derived from the same `bare` flag.
**Implementation:** `getRepoDir` (`backup.go:55`), `cloneNewRepo` (`backup.go:86–98`), `updateExistingRepo` (`backup.go:62–68`) each branch on `bare`.
**Trade-offs:** Simple; consistent. But switching `bare` between runs produces orphaned directories silently because the directory name changes — no code detects or warns about this.

### Decision 2: `git pull` for non-bare updates

**Context:** Simplest command to update a working copy.
**Implementation:** `backup.go:67`.
**Trade-offs:** Only updates the checked-out branch. All other branches in the local repo are not refreshed. For a backup tool, `git fetch --all --prune` is more correct.

### Decision 3: `--mirror` for bare clones, `remote update --prune` for updates

**Context:** Full backup fidelity — all refs, including PRs/tags.
**Implementation:** `backup.go:65`, `backup.go:95`.
**Trade-offs:** Correct for the backup use case. `--prune` removes refs deleted upstream, keeping the mirror clean.

### Decision 4: Global injected vars for testability

**Context:** Go has no interface-based I/O injection here; instead package-level vars are swapped in tests.
**Implementation:** `backup.go:16–20`; tests reassign and defer-restore them.
**Trade-offs:** Works, but is global mutable state. Parallel test runs would require per-test isolation.

---

## Current State

### What's Working

- Bare mirror repos are fully updated including pruning stale refs.
- Non-bare repos are updated on the default branch.
- Both paths have subprocess test coverage via the `TestHelper*Process` pattern.
- Concurrency is bounded; `backUp` is safe to call from goroutines.

### Known Issues

- `git pull` only updates the checked-out branch (backup.go:67). Non-default branches silently diverge from remote.
- No detection when `repoDir` exists but is not a valid git repo (e.g. interrupted clone). Git errors are logged but the directory is not remediated.
- No detection of bare/non-bare mismatch between runs.
- `cloneNewRepo` calls `log.Fatalf` on URL parse failure (`backup.go:88`), which kills the whole process from inside a goroutine, bypassing `WaitGroup` and the semaphore.

### Technical Debt

- Subprocess test helpers use positional `os.Args` index checks (`backup_test.go:110, 134`) — fragile if test binary flags change.
- `TestBareBackup` does not assert `--prune` is passed to `git remote update`.
- `useHTTPSClone` and `ignorePrivate` are global `*bool` vars in `git_repository_clone.go:22–23`, not passed through the call chain.
- All per-repo errors are swallowed by `handleGitRepositoryClone`; the process exits 0 even on partial failure.

---

## Future Enhancements

### High Priority

- [ ] Replace `git pull` with `git fetch --all --prune` for non-bare updates (`backup.go:67`) to back up all branches.
- [ ] Detect and re-clone corrupt/incomplete repos: run `git -C <dir> rev-parse --git-dir` before updating; if it fails, remove and re-clone.

### Medium Priority

- [ ] Detect bare/non-bare mismatch between runs and warn the user (or re-clone into the correct form).
- [ ] Replace `log.Fatalf` in `cloneNewRepo` (`backup.go:88`) with `return nil, err`.
- [ ] Fix subprocess test helpers to use env-var-passed arguments instead of positional `os.Args` index.
- [ ] Add `--prune` assertion to `TestHelperRemoteUpdateProcess`.

### Low Priority / Nice to Have

- [ ] Pass `appConfig` struct into `cloneNewRepo`/`updateExistingRepo` instead of relying on package-level globals.
- [ ] Propagate per-repo errors upward so the process exits non-zero on partial failure.

---

## Testing

### Current Coverage

- `TestBackup` (`backup_test.go:39–71`): non-bare clone of new repo.
- `TestBareBackup` (`backup_test.go:72–103`): bare clone of new repo and update of existing bare repo.
- `TestHelperPullProcess` / `TestHelperCloneProcess` / `TestHelperRemoteUpdateProcess` (`backup_test.go:105–139`): subprocess validators for each git command.

### Testing Gaps

- No test for update of an existing non-bare repo (only bare update is tested).
- No test for the `git pull` vs `git fetch` distinction.
- No test for corrupt/missing repo directory.
- No test for bare/non-bare mismatch.
- `--prune` flag not asserted in the remote-update subprocess validator.

---

## Documentation

### Current Documentation

- README covers `--bare` flag usage briefly.
- No dedicated developer documentation for the clone/update dispatch logic.

### Documentation Needs

- Document the implication of switching `--bare` between runs (orphaned directories).
- Document that non-bare backups only track the default branch.

---

## Dependencies

### External Dependencies

- `git` binary on PATH (checked by `checkGitAvailability` before any clone).

### Internal Dependencies

- `getRepoDir` (`backup.go:50–58`) — determines target path.
- `appConfig.bare` — drives all branching.
- `execCommand` injected var — all subprocess calls.
- `appFS` injected var — directory existence check.
- Concurrency semaphore in `handleGitRepositoryClone`.

---

## Notes

**Discovered Information:**
- The bare path (`--mirror` + `remote update --prune`) is correct for backup fidelity; the non-bare path (`pull`) only covers the default branch.
- Switching `bare` between runs is silent — old directory is left behind with no warning.
- `log.Fatalf` in a goroutine (`cloneNewRepo`, `backup.go:88`) is a latent bug that can kill the process mid-backup.

**Retrospective Assessment:**
- The bare update path is well-designed and complete.
- The non-bare update path should use `git fetch --all --prune` instead of `git pull`.
- Test coverage for the update paths is partial (bare update tested; non-bare update not tested).

---

*This retrospective plan was created by analyzing existing code. Use `/start-feature existing-repo-update-strategy` to begin making improvements.*
