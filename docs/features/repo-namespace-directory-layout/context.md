# Repo Namespace Directory Layout - Context & Decisions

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

| File | Role |
|---|---|
| `backup.go:50–58` | `getRepoDir` — sole implementation |
| `repositories.go:31–36` | `Repository` struct (`Name`, `Namespace`) |
| `backup.go:36–44` | `backUp` — sole caller |
| `backup_test.go:39–103` | Indirect coverage via `TestBackup` / `TestBareBackup` |

---

## Important Decisions

- `path.Join` (not `filepath.Join`) is used — forward-slash semantics, incorrect on Windows.
- Empty `Namespace` is handled implicitly: `path.Join` drops empty segments silently, collapsing to `<backupDir>/<repoName[.git]>`.
- Bare clones get a `.git` suffix; this is the only place in the codebase that applies this suffix.

---

## Gotchas & Learnings

- Tests reconstruct the expected path manually using `path.Join(backupDir, repo.Name)` without referencing `getRepoDir` — so a change to `getRepoDir` logic would not fail the existing tests.
- The namespace non-empty path (`<backupDir>/<namespace>/<repoName>`) is never exercised in tests.
- `path` vs `filepath` is a shared issue with `setupBackupDir`; see `docs/features/backup-directory-auto-provisioning/implementation.md` for context.

---

*This context file was created retrospectively by analysing existing code.*
