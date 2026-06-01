# Backup Directory Auto-Provisioning - Implementation Plan (Retrospective)

**Status:** Implemented (Documented Retrospectively)
**Originally Implemented:** Unknown
**Documented:** 2026-05-31
**Last Updated:** 2026-05-31

---

## Executive Summary

`setupBackupDir` derives a namespaced directory path for the current backup run from the service name (or custom host URL), then creates it if absent. Every repository backup lands under `<base>/<githost>/<namespace>/<repo>`, where `<base>` defaults to `~/.gitbackup` or the user-supplied `--backupdir`. The feature is the single chokepoint for backup directory layout across all five supported services.

**Note:** This is a retrospective implementation plan created by analysing the existing codebase. The feature has already been implemented.

---

## Goals

### Primary Goals

- Derive a deterministic, service-namespaced backup directory from minimal configuration.
- Create the directory tree on first run without user intervention.
- Accept an optional `--backupdir` override for non-default storage locations.

### Success Criteria

- [x] Default path `~/.gitbackup/<githost>` created automatically when `--backupdir` is absent.
- [x] Custom `--backupdir` is honoured and appended with the githost component.
- [x] Custom `--githost.url` hostname is extracted and used as the directory component.
- [x] Directory is created with `MkdirAll` (no error if it already exists).
- [x] FS abstracted via `afero` so tests run without touching the real filesystem.
- [ ] `setupBackupDir` returns an error instead of calling `panic`/`log.Fatal`.
- [ ] `filepath.Join` used instead of `path.Join` (Windows correctness).
- [ ] Empty/unknown service detected before directory creation.

---

## Current Architecture

### Key Components

| File | Lines | Role |
|---|---|---|
| `backup.go` | 102–134 | `setupBackupDir` — githost derivation + path assembly |
| `backup.go` | 136–138 | `createBackupRootDirIfRequired` — `MkdirAll` wrapper |
| `backup.go` | 16–20 | Package-level vars: `appFS`, `gethomeDir` (testable hooks) |
| `main.go` | 23–28 | `knownServices` map: service name → default hostname |
| `options.go` | 29–32 | `--backupdir` CLI flag |
| `options.go` | 207 | `setupBackupDir` call site inside `buildConfig` |
| `config.go` | 7 | `appConfig.backupDir` field |
| `config_file.go` | 42 | `fileConfig.BackupDir` / YAML `backup_dir` |
| `config_file.go` | 131 | `fileConfigToAppConfig` mapping |
| `backup_test.go` | 141–246 | `TestSetupBackupDir` — 12-case table-driven test |

### Data Flow

```
CLI --backupdir / YAML backup_dir
         │
         ▼
   buildConfig() [options.go:115]
         │  merges CLI + config file into appConfig
         │
         ▼
   setupBackupDir(&c.backupDir, &c.service, &c.gitHostURL) [options.go:207]
         │
         ├─ githostURL non-empty? → url.Parse → .Host
         └─ githostURL empty?    → knownServices[service]
                  │
                  ├─ backupDir empty?  → gethomeDir() + "/.gitbackup/" + githost
                  └─ backupDir set?    → backupDir + "/" + githost
                           │
                           ▼
              createBackupRootDirIfRequired(backupPath)
              appFS.MkdirAll(backupPath, 0771)
                           │
                           ▼
              c.backupDir = backupPath → passed to backUp() per repo
```

### Integration Points

- **`knownServices` map** (`main.go:23–28`): sole authority on service-name → default hostname. Also used by `validateConfig` (`options.go:213`) and `handleValidateConfig` (`config_file.go:181`).
- **`--githost.url`** (`options.go:27–28`): when set, completely overrides `knownServices`. Only the `.Host` component of the parsed URL is used; scheme and path are discarded.
- **`gethomeDir`** (`backup.go:19`): a package-level var wrapping `homedir.Dir` from `github.com/mitchellh/go-homedir`. Replaceable in tests.
- **`appFS`** (`backup.go:17`): `afero.Fs` var defaulting to `afero.NewOsFs()`, swapped to `afero.NewMemMapFs()` in tests.

---

## Implementation Details

### Phase 1: Core Functionality (COMPLETED)

- `setupBackupDir` accepts three string pointers: `backupDir`, `service`, `githostURL`.
- Githost is resolved: custom URL hostname takes precedence over `knownServices` lookup.
- Base path is resolved: explicit `backupDir` takes precedence over `~/.gitbackup`.
- `path.Join(base, githost)` assembles the final path.
- `createBackupRootDirIfRequired` calls `appFS.MkdirAll(path, 0771)`.
- Return value is the resolved path string; `buildConfig` overwrites `c.backupDir` with it.

### Phase 2: Enhancements (COMPLETED)

- `afero` abstraction added so `TestSetupBackupDir` exercises creation logic without real I/O.
- `gethomeDir` made a package-level var for the same testability reason.
- YAML config (`backup_dir`) plumbed through `fileConfigToAppConfig` → fully unified before `setupBackupDir` is called.

### Phase 3: Potential Improvements (NOT STARTED)

See Future Enhancements below.

---

## Key Technical Decisions

### Decision 1: `afero` for filesystem abstraction
**Context:** Needed to test directory creation without real disk I/O.  
**Implementation:** `appFS = afero.NewOsFs()` at `backup.go:17`; tests swap to `afero.NewMemMapFs()`.  
**Trade-offs:** Adds a dependency; keeps tests hermetic and fast.

### Decision 2: githost appended to base path
**Context:** Multiple services may be backed up to the same `--backupdir`; namespacing by githost prevents collisions.  
**Implementation:** `path.Join(*backupDir, gitHost)` at `backup.go:126`.  
**Trade-offs:** User cannot place github and gitlab repos in the same flat directory; this is intentional.

### Decision 3: `setupBackupDir` mutates config via pointer, called inside `buildConfig`
**Context:** Keeps the call site in the config-build phase rather than scattering it across service handlers.  
**Implementation:** `options.go:207` calls `setupBackupDir` and overwrites `c.backupDir` before returning.  
**Trade-offs:** `setupBackupDir` has a side effect (creates a directory) during config building, which is surprising.

---

## Current State

### What's Working

- All five services (github, gitlab, bitbucket, forgejo, custom URL) correctly derive a namespaced path.
- Directory is created on first run; existing directories are left unchanged.
- `--backupdir` and `backup_dir` YAML key are fully supported.
- 12-case table-driven test covers the main combinatorial space.

### Known Issues

- `backup.go:111`: `panic` on `url.Parse` error — inconsistent with the rest of the codebase which uses `log.Fatal`/`log.Fatalf`.
- `backup.go:122–124`: `log.Fatal` on `gethomeDir` failure — exits the process, bypasses deferred cleanup, untestable.
- `backup.go:121,126`: `path.Join` instead of `filepath.Join` — produces wrong separators on Windows.
- `backup.go:108–116`: unknown service (not in `knownServices`) silently sets `gitHost = ""`, creating `~/.gitbackup/` with no host component. `validateConfig` runs after this.
- `backup.go:137`: directory permissions `0771` — group-execute bit is unusual for a user backup directory; inconsistent with `config_file.go:103` which uses `0755`.

### Technical Debt

- `var err error` declared at `backup.go:106` is effectively dead; the only `err` assigned before use is the scoped `u, err :=` at `backup.go:109`.
- `setupBackupDir` should return `(string, error)` to allow the caller to handle failures gracefully.
- Test coverage missing for: `gethomeDir` error branch, invalid `githostURL`, empty service name.

---

## Future Enhancements

### High Priority

- [ ] Replace `panic` (`backup.go:111`) and `log.Fatal` (`backup.go:122`) with returned errors — propagate through `buildConfig` (`options.go`) to `main.go`.
- [ ] Switch `path.Join` → `filepath.Join` at `backup.go:121`, `backup.go:126`, and `backup.go:57` (`getRepoDir`).
- [ ] Validate that `gitHost` is non-empty after `knownServices` lookup and surface a clear error before directory creation.

### Medium Priority

- [ ] Add `setupBackupDir` test cases for: `gethomeDir` error, invalid URL, empty service name.
- [ ] Normalise directory permissions: choose `0750` or `0700` consistently and align with `handleInitConfig`.

### Low Priority / Nice to Have

- [ ] Add a post-creation writability probe so a permissions problem is reported at startup, not mid-clone.
- [ ] Remove the unused outer `var err error` at `backup.go:106` (static analysis hygiene).

---

## Testing

### Current Coverage

`backup_test.go:141–246` — `TestSetupBackupDir`: 12 table cases covering all four known services (github/gitlab/bitbucket/forgejo) in both default-home and custom-`backupdir` modes, plus custom URLs for three services. Uses `afero.NewMemMapFs()`.

### Testing Gaps

- `gethomeDir` error branch (`backup.go:122`) — currently untestable because `log.Fatal` exits.
- Invalid `githostURL` (panic branch at `backup.go:111`).
- Unknown/empty service name producing `gitHost = ""`.

---

## Documentation

### Current Documentation

None beyond inline comments on `setupBackupDir` and `createBackupRootDirIfRequired`.

### Documentation Needs

- README or `--help` text does not describe the `<base>/<githost>` layout; users may not know where repos land.
- `knownServices` map is undocumented; adding a new service requires knowing to edit it.

---

## Dependencies

### External Dependencies

- `github.com/mitchellh/go-homedir` — cross-platform home directory resolution (`backup.go:11`, `backup.go:19`).
- `github.com/spf13/afero` — filesystem abstraction (`backup.go:12`, `backup.go:17`).

### Internal Dependencies

- `knownServices` map (`main.go:23–28`).
- `appConfig.backupDir`, `appConfig.service`, `appConfig.gitHostURL` (`config.go`).
- `--backupdir` / `backup_dir` config plumbing (`options.go:29–32`, `config_file.go:42`, `config_file.go:131`).

---

## Notes

**Discovered Information:**
- `setupBackupDir` is called inside `buildConfig` at `options.go:207`, before `validateConfig` at `options.go:213`. This means an invalid service name creates a malformed directory before the config is rejected.
- The `path` vs `filepath` discrepancy exists across both `setupBackupDir` and `getRepoDir` — it is a latent cross-platform bug affecting the whole backup path assembly, not just this function.
- The package-level function var pattern (`execCommand`, `gethomeDir`, `lookPath`, `appFS`) is used consistently throughout `backup.go` and is the project's standard approach to testability without interfaces.

**Retrospective Assessment:**
- The core logic is simple and correct for Unix/macOS. The main risks are Windows path separators and the `panic`/`log.Fatal` error handling, both of which would be straightforward to fix.
- `afero` integration is clean and the existing test coverage is good for the happy path.

---

*This retrospective plan was created by analysing existing code. Use `/start-feature backup-directory-auto-provisioning` to begin making improvements.*
