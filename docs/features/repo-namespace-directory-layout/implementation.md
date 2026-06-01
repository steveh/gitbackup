# Repo Namespace Directory Layout - Implementation Plan (Retrospective)

**Status:** Implemented (Documented Retrospectively)
**Originally Implemented:** Unknown
**Documented:** 2026-05-31
**Last Updated:** 2026-05-31

---

## Executive Summary

`getRepoDir` (`backup.go:50–58`) computes the local filesystem path for a cloned repository: `<backupDir>/<namespace>/<repoName>` for normal clones, or `<backupDir>/<namespace>/<repoName>.git` when `bare=true`. If the repository has no namespace, the middle segment is silently dropped by `path.Join`, yielding `<backupDir>/<repoName[.git]>`. This function is the single source of truth for where each repository lives on disk, and is called once per repository in `backUp` (`backup.go:36`).

**Note:** This is a retrospective implementation plan created by analysing the existing codebase. The feature has already been implemented.

---

## Goals

### Primary Goals

- Produce a deterministic, namespaced local directory path for every cloned repository.
- Support both bare (`.git`-suffixed) and working-tree clone layouts.

### Success Criteria

- [x] Namespace-present, non-bare: `<backupDir>/<namespace>/<repoName>`
- [x] Namespace-present, bare: `<backupDir>/<namespace>/<repoName>.git`
- [x] Namespace-empty, non-bare: `<backupDir>/<repoName>` (via `path.Join` empty-segment drop)
- [x] Namespace-empty, bare: `<backupDir>/<repoName>.git`
- [x] Used consistently by both clone and update paths in `backUp`
- [ ] Namespace non-empty case covered by a unit test
- [ ] `path.Join` → `filepath.Join` for Windows compatibility
- [ ] Direct unit test for `getRepoDir` return value

---

## Current Architecture

### Key Components

| File | Role |
|---|---|
| `backup.go:50–58` | `getRepoDir` implementation |
| `repositories.go:31–36` | `Repository` struct — `Name` and `Namespace` fields |
| `backup.go:36–44` | `backUp` — sole caller; uses result for stat, update, and clone |
| `backup_test.go:39–103` | `TestBackup` / `TestBareBackup` — indirect coverage (empty-namespace only) |

### Data Flow

```
backUp(backupDir, repo, bare, ...)
  │
  ├─ repoDir := getRepoDir(backupDir, repo, bare)
  │     ├─ bare=true  → dirName = repo.Name + ".git"
  │     └─ bare=false → dirName = repo.Name
  │     └─ return path.Join(backupDir, repo.Namespace, dirName)
  │
  ├─ appFS.Stat(repoDir) → exists?
  │     ├─ exists    → updateExistingRepo(repoDir, ...)
  │     └─ not exist → cloneNewRepo(repoDir, ...)
```

### Integration Points

- `backupDir` is the host-namespaced root produced by `setupBackupDir` (e.g. `~/.gitbackup/github.com`).
- `repo.Namespace` is populated per-service: GitHub uses the repo owner login; GitLab uses the project namespace; Bitbucket uses the workspace slug; Forgejo uses the owner login.
- Both `updateExistingRepo` and `cloneNewRepo` receive `repoDir` as the target path — they do not re-derive it.

---

## Implementation Details

### Phase 1: Core Functionality (COMPLETED)

```go
// backup.go:50–58
func getRepoDir(backupDir string, repo *Repository, bare bool) string {
    dirName := repo.Name
    if bare {
        dirName = repo.Name + ".git"
    }
    return path.Join(backupDir, repo.Namespace, dirName)
}
```

The empty-namespace case works because `path.Join` drops empty path segments: `path.Join("/base", "", "repo")` → `"/base/repo"`.

### Phase 2: Enhancements (COMPLETED)

None beyond Phase 1.

### Phase 3: Potential Improvements (NOT STARTED)

See Future Enhancements below.

---

## Key Technical Decisions

### Decision 1: Implicit Empty-Namespace Handling via path.Join
**Context:** Some services may not populate `Namespace`; an explicit branch would add noise.
**Implementation:** `path.Join` silently drops empty segments.
**Trade-offs:** Concise, but the behaviour is not asserted by any test and relies on undocumented `path.Join` semantics. If a service returns a namespace of `""` vs `"/"` vs `" "`, results will differ silently.

### Decision 2: `path` Package (not `filepath`)
**Context:** `path` uses forward-slash semantics regardless of OS.
**Implementation:** `backup.go:57` imports `"path"`, not `"path/filepath"`.
**Trade-offs:** Produces incorrect paths on Windows. Same issue as `setupBackupDir` (`backup.go:121`, `backup.go:126`).

---

## Current State

### What's Working

- Correct directory paths on Linux and macOS for all four services
- Bare and non-bare layouts are correctly differentiated
- Single function used by both clone and update paths — no divergence risk

### Known Issues

None affecting Linux/macOS runtime behaviour.

### Technical Debt

1. **`path` instead of `filepath`** (`backup.go:57`): produces wrong paths on Windows.
2. **No direct unit test** for `getRepoDir`. Tests at `backup_test.go:62` and `backup_test.go:95` reconstruct the expected path manually and pre-create it — they do not call `getRepoDir` or assert its return value.
3. **Namespace non-empty case untested**: all existing tests use `repo.Namespace = ""`.
4. **Implicit empty-namespace contract unasserted**: the `path.Join` empty-segment drop is relied upon but never tested.

---

## Future Enhancements

### High Priority

- [ ] Replace `path.Join` with `filepath.Join` for Windows compatibility

### Medium Priority

- [ ] Add a direct unit test for `getRepoDir` covering: namespace set + bare, namespace set + non-bare, namespace empty + bare, namespace empty + non-bare
- [ ] Assert the implicit empty-namespace behaviour explicitly (or add an explicit guard with a comment)

### Low Priority / Nice to Have

- [ ] Consider a named constant or comment clarifying that `path.Join` drops empty segments

---

## Testing

### Current Coverage

- `TestBackup` (`backup_test.go:39–70`): exercises `backUp` → `getRepoDir` with `Namespace=""`, non-bare. Does not assert `getRepoDir` return value directly.
- `TestBareBackup` (`backup_test.go:72–103`): same with `bare=true`.

### Testing Gaps

- No test with non-empty `Namespace`.
- No direct assertion on `getRepoDir` return value.
- Empty-namespace path-collapse behaviour not explicitly asserted.

---

## Documentation

### Current Documentation

- Not documented in README.

### Documentation Needs

- None required externally; this is an internal path-resolution function.

---

## Dependencies

### External Dependencies

- `"path"` standard library — `path.Join`

### Internal Dependencies

- `backup-directory-auto-provisioning` — provides `backupDir` input
- `cross-service-repository-listing` — provides `*Repository` with `Name` and `Namespace`
- `bare-clone-mirror-mode` (Deferred) — `bare` parameter controls `.git` suffix

---

## Notes

**Discovered Information:**
- `getRepoDir` is the only place in the codebase that appends `.git` to directory names — the suffix choice is not duplicated elsewhere.
- The `path` vs `filepath` issue is shared with `setupBackupDir` and is already noted in `docs/features/backup-directory-auto-provisioning/implementation.md`.

**Retrospective Assessment:**
- Minimal and correct for the primary use cases.
- The `path`/`filepath` issue and missing namespace tests are the only meaningful gaps.

---

*This retrospective plan was created by analysing existing code. Use `/start-feature repo-namespace-directory-layout` to begin making improvements.*
