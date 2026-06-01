# Config File / CLI Flag Override Precedence - Implementation Plan (Retrospective)

**Status:** Implemented (Documented Retrospectively)
**Originally Implemented:** Unknown
**Documented:** 2026-05-31
**Last Updated:** 2026-05-31

---

## Executive Summary

`buildConfig` (`options.go:115`) produces the final merged `appConfig` used by every command. When a config file is present it is loaded first as the base, then only CLI flags that were *explicitly set* by the user (detected via `cCtx.IsSet()`) override those values. Flags that were not passed on the command line keep their config-file values. When no config file is found, all values come directly from the CLI context (including flag defaults).

Migration flags (`github.createUserMigration`, `github.createUserMigrationRetry`, `github.createUserMigrationRetryMax`, `github.listUserMigrations`, `github.waitForUserMigration`) are intentionally excluded from the YAML config and always read from the CLI context regardless of whether a config file is present.

**Note:** This is a retrospective implementation plan created by analyzing the existing codebase. The feature has already been implemented.

---

## Goals

### Primary Goals
- Config file values are used as defaults; CLI flags act as targeted overrides.
- Users running `gitbackup` in cron with a config file can still pass one-off CLI flags without editing the file.
- Migration flags, which are invocation-specific, are never read from the config file.

### Success Criteria
- [x] `cCtx.IsSet()` guards all twelve mergeable fields in the config-file branch
- [x] Migration flags unconditionally read from CLI in both branches
- [x] `setupBackupDir` called post-merge to resolve the final backup directory
- [ ] YAML zero values for absent keys match CLI flag defaults
- [ ] Boolean flags cannot be overridden back to `false` via CLI when config file sets them `true`

---

## Current Architecture

### Key Components

| File | Role |
|---|---|
| `options.go:115–208` | `buildConfig` — the merge function |
| `options.go:14–110` | CLI flag definitions including `Value` defaults |
| `config_file.go:140–163` | `loadConfigFile` — YAML unmarshal into `fileConfig` |
| `config_file.go:65–91` | `fileConfigToAppConfig` — maps `fileConfig` fields to `appConfig` |
| `config_file.go:30–64` | `fileConfig` struct — YAML-loadable subset of `appConfig` fields |
| `config.go` | `appConfig` struct definition |
| `main.go:45` | `buildConfig` call site; result passed to all handlers |
| `config_file_test.go` | Tests for merge logic |

### Data Flow

```
main.go action handler
    └─► buildConfig(cCtx)
            ├─ resolveConfigPath → stat → loadConfigFile → fileConfigToAppConfig
            │       └─ yaml.Unmarshal into zero-initialized fileConfig
            │               └─ fileConfigToAppConfig → base appConfig (Branch A)
            │
            ├─ Branch A (config file loaded):
            │       for each of 12 fields:
            │           if cCtx.IsSet(flag): c.field = cCtx.Value(flag)
            │       migration flags unconditionally: c.field = cCtx.Value(flag)
            │
            └─ Branch B (no config file):
                    all fields: c.field = cCtx.Value(flag)  (includes CLI defaults)
            │
            └─► setupBackupDir(&c.backupDir, &c.service, &c.gitHostURL)
            └─► return &c
```

### Mergeable Fields (Branch A, guarded by `cCtx.IsSet()`)

| CLI flag | `appConfig` field |
|---|---|
| `service` | `c.service` |
| `githost.url` | `c.gitHostURL` |
| `backupdir` | `c.backupDir` |
| `ignore-private` | `c.ignorePrivate` |
| `ignore-fork` | `c.ignoreFork` |
| `use-https-clone` | `c.useHTTPSClone` |
| `bare` | `c.bare` |
| `github.repoType` | `c.githubRepoType` |
| `github.namespaceWhitelist` | `c.githubNamespaceWhitelist` |
| `gitlab.projectVisibility` | `c.gitlabProjectVisibility` |
| `gitlab.projectMembershipType` | `c.gitlabProjectMembershipType` |
| `forgejo.repoType` | `c.forgejoRepoType` |

### Migration Fields (always from CLI, both branches)

| CLI flag | `appConfig` field |
|---|---|
| `github.createUserMigration` | `c.githubCreateUserMigration` |
| `github.createUserMigrationRetry` | `c.githubCreateUserMigrationRetry` |
| `github.createUserMigrationRetryMax` | `c.githubCreateUserMigrationRetryMax` |
| `github.listUserMigrations` | `c.githubListUserMigrations` |
| `github.waitForUserMigration` | `c.githubWaitForMigrationComplete` |

---

## Implementation Details

### Phase 1: Core Functionality (COMPLETED)

- Two-branch `buildConfig`: config-file-loaded path vs CLI-only path.
- `cCtx.IsSet()` guards on all twelve mergeable fields in Branch A.
- `setupBackupDir` called after merge to resolve final backup directory path.
- Migration flags hard-excluded from YAML (`fileConfig` struct simply does not contain them).

### Phase 2: Enhancements (COMPLETED)

- `github.namespaceWhitelist` merge added with comma-split handling.
- `config_file_test.go` tests cover basic YAML load, CLI override of service, and no-config-file path.

### Phase 3: Potential Improvements (NOT STARTED)

See Future Enhancements below.

---

## Key Technical Decisions

### Decision 1: `cCtx.IsSet()` for Merge Guard
**Context:** urfave/cli v2 does not distinguish "flag not passed" from "flag passed with its default value" by just reading the value. `IsSet` returns true only when the user explicitly provided the flag.
**Implementation:** Every mergeable field in Branch A is behind `if cCtx.IsSet(flagName)`.
**Trade-offs:** Correct for all types. However, `IsSet` also returns true when the flag is set via an environment variable (urfave/cli v2 behaviour) — the tests do not cover this interaction.

### Decision 2: Migration Flags Always from CLI
**Context:** Migration operations are invocation-specific and not suitable for persistent config. Documented at `config_file.go:36–37`.
**Implementation:** In Branch A, migration fields are read unconditionally from `cCtx` (no `IsSet` guard). In Branch B, they are read the same way.
**Trade-offs:** Cannot persist migration defaults in config file. Intentional.

### Decision 3: `fileConfig` as a Subset Struct
**Context:** Not all `appConfig` fields are YAML-loadable. Using a dedicated `fileConfig` struct enforces the boundary at the type level.
**Implementation:** `fileConfigToAppConfig` maps `fileConfig` → `appConfig`. Migration fields are absent from `fileConfig`.
**Trade-offs:** Adding a new field requires touching both structs and the mapper function. The mapper has no test of its own.

---

## Current State

### What's Working
- CLI flags correctly override config file values when explicitly set.
- Config file values are preserved when a flag is not passed.
- Migration flags are always CLI-driven regardless of config file presence.
- `setupBackupDir` correctly post-processes the merged `backupDir`.

### Known Issues

1. **YAML absent keys produce empty strings, not CLI defaults (Bug):** `loadConfigFile` zero-initialises `fileConfig` before unmarshal. A partial YAML file (e.g. only `service: gitlab`, no `github.repo_type`) results in `appConfig.githubRepoType = ""` instead of the CLI default `"all"`. The CLI-only branch (Branch B) would return `"all"`. The fix: seed with `defaultFileConfig()` before unmarshalling. Affected fields: `service` (default `"github"`), `githubRepoType` (default `"all"`), `gitlabProjectVisibility` (default `"internal"`), `gitlabProjectMembershipType` (default `"all"`), `forgejoRepoType` (default `"user"`).

2. **Booleans cannot be overridden back to `false` via CLI (Design Limitation):** If the config file sets `bare: true` and the user passes no `--bare` flag, `c.bare` remains `true` — correct. But if the user wants to run without bare mode for one invocation, there is no way to pass `--bare=false`; urfave/cli v2 has no built-in negation flag pattern. The only workaround is editing the config file. Affected flags: `ignore-private`, `ignore-fork`, `use-https-clone`, `bare`.

3. **Migration defaults not tested in Branch A:** Lines 177–181 are reached by any test with a config file, but no test asserts the expected values of migration fields. `githubCreateUserMigrationRetry` defaults to `true` and `githubCreateUserMigrationRetryMax` defaults to `5` (options.go:69–74); these are not verified in the config-file-present branch.

### Technical Debt

1. **`fileConfigToAppConfig` has no dedicated test:** The mapping function is exercised only indirectly through `TestInitConfigWithConfigFile`. A wrong field mapping would not be caught until a downstream integration test failed.
2. **`cCtx.IsSet()` and environment variables:** urfave/cli v2 returns `IsSet == true` when a flag is set via its corresponding environment variable. The merge logic does not document or test this interaction. An env var like `SERVICE=bitbucket` with a config file setting `service: github` would let the env var override the config file, which may be surprising.
3. **`github.namespaceWhitelist` Branch A vs Branch B asymmetry:** Branch A only splits and assigns if `len(ns) > 0` (options.go:162–164). Branch B does the same (options.go:201–204). Symmetric. However, neither branch handles the case where the config file sets a whitelist and the CLI passes `--github.namespaceWhitelist=""` (empty string) — the `IsSet` check would trigger but `len(ns) == 0` would skip the assignment, leaving the config-file whitelist in place. Passing an empty whitelist cannot clear a config-file-defined whitelist.

---

## Future Enhancements

### High Priority
- [ ] Fix YAML absent-key defaults: change `var cfg fileConfig` + `yaml.Unmarshal(data, &cfg)` to `cfg := defaultFileConfig(); yaml.Unmarshal(data, &cfg)` in `loadConfigFile` (`config_file.go:146`).
- [ ] Add test asserting migration field defaults in Branch A (config-file-present path).

### Medium Priority
- [ ] Document the `IsSet` + environment variable interaction in code comments.
- [ ] Add a test for the `github.namespaceWhitelist = ""` edge case (cannot clear a YAML-defined whitelist via CLI).
- [ ] Add a dedicated unit test for `fileConfigToAppConfig`.

### Low Priority / Nice to Have
- [ ] Consider explicit negation flags (`--no-bare`, `--no-ignore-private`) to allow overriding `true` config-file booleans from the CLI.
- [ ] Document the boolean override limitation in the README or config file template.

---

## Testing

### Current Coverage (`config_file_test.go`)

| Test | Coverage |
|---|---|
| `TestInitConfigWithConfigFile` | Branch A: YAML loaded, no CLI overrides; verifies service, bool fields, gitlab sub-fields |
| `TestInitConfigCLIOverridesConfigFile` | Branch A: `--service` CLI override; unset bool survives from config file |
| `TestInitConfigNoConfigFile` | Branch B: CLI-only path, checks flag defaults |

### Testing Gaps
- No test for partial YAML file missing keys with non-empty defaults (the absent-key bug).
- No test for boolean override back to `false`.
- No test for migration fields in Branch A.
- No test for `github.namespaceWhitelist` in either branch.
- No test for `forgejo.repoType` merge.
- No test for the `IsSet` + env-var interaction.
- `fileConfigToAppConfig` not tested in isolation.

---

## Documentation

### Current Documentation
- Inline comment at `options.go:112–114` describes the intent.
- Comment at `config_file.go:36–37` notes migration flags are intentionally excluded.

### Documentation Needs
- Document the boolean-cannot-be-reset-to-false limitation for users.
- Document the env-var + `IsSet` interaction.
- Document the absent-key default gap until it is fixed.

---

## Dependencies

### Internal Dependencies
- `config_file.go`: `loadConfigFile`, `fileConfigToAppConfig`, `fileConfig`
- `backup.go`: `setupBackupDir` (called at end of `buildConfig`)
- `options.go` flag definitions: `Value` fields define Branch B defaults
- `config.go`: `appConfig` struct

---

## Notes

**Discovered Information:**
- `defaultFileConfig()` exists in `config_file.go` and returns a `fileConfig` with the correct string defaults, but is only used in `handleInitConfig` (to write the template). It is never used during loading. Applying it before `yaml.Unmarshal` would fix the absent-key bug with a one-line change.
- The `setupBackupDir` call at `options.go:207` mutates `c.backupDir` in place post-merge. The stored value in `appConfig` is therefore always the fully-resolved path including the githost suffix, not the raw user-provided value.

**Retrospective Assessment:**
- The `cCtx.IsSet()` pattern is the correct approach for this problem and is applied consistently.
- The absent-key default gap is the most impactful bug: a user with a minimal config file gets empty strings for fields they did not set, while a user without a config file gets correct defaults.

---

*This retrospective plan was created by analyzing existing code. Use `/start-feature config-file-cli-flag-override-precedence` to begin making improvements.*
