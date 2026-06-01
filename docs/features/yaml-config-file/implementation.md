# YAML Config File - Implementation Plan (Retrospective)

**Status:** Implemented (Documented Retrospectively)
**Originally Implemented:** Unknown
**Documented:** 2026-05-31
**Last Updated:** 2026-05-31

---

## Executive Summary

The YAML config file feature allows users to persist all backup configuration in a `gitbackup.yml` file at an OS-standard location, rather than passing flags on every invocation. The CLI provides `init` and `validate` subcommands for file management. At runtime, `buildConfig` uses the file as a base and applies only explicitly-provided CLI flags as overrides, using `urfave/cli`'s `IsSet` to distinguish user-supplied flags from defaults.

**Note:** This is a retrospective implementation plan created by analyzing the existing codebase. The feature has already been implemented.

---

## Goals

### Primary Goals
- Persist backup configuration across invocations without repeating flags
- Support an OS-standard config path per platform (XDG/AppData)
- Allow CLI flags to override any config file field
- Provide `init` (generate default) and `validate` (check correctness + env vars) subcommands

### Success Criteria
- [x] `fileConfig` struct covers all non-migration fields with YAML keys
- [x] `buildConfig` merges file base + explicit CLI overrides correctly via `cCtx.IsSet`
- [x] `init` subcommand creates default config file, refuses to overwrite
- [x] `validate` subcommand checks service, field values, and required env vars
- [x] OS-standard path resolution (`~/.config/gitbackup/gitbackup.yml` on Linux)
- [x] Well-tested (9 test cases in `config_file_test.go`)
- [ ] Test coverage for forgejo and bitbucket validation paths
- [ ] Test coverage for invalid YAML input to `loadConfigFile`
- [ ] Eliminate duplicated `--config` flag declaration (defined in 3 places)

---

## Current Architecture

### Key Components

| File | Role |
|---|---|
| `config_file.go` | All config-file logic: structs, path resolution, init, load, validate, conversion |
| `config.go` | `appConfig` struct — the runtime config consumed by the rest of the app |
| `options.go:14–18` | `--config` flag definition |
| `options.go:115–209` | `buildConfig` — merge logic; entry point at start of every backup run |
| `main.go:58–85` | `init` and `validate` subcommand wiring |
| `config_file_test.go` | Unit tests |
| `helpers.go:56–65` | `validGitlabProjectMembership` — called from `handleValidateConfig` |

### Data Flow

```
CLI invocation
  └─ buildConfig (options.go:115)
       ├─ resolveConfigPath → loadConfigFile → fileConfigToAppConfig → base appConfig
       ├─ for each flag: if cCtx.IsSet(flag) → overwrite base with CLI value
       ├─ migration fields always read from CLI (never from file)
       └─ setupBackupDir → appConfig returned to caller
```

```
gitbackup init [--config path]
  └─ handleInitConfig → resolveConfigPath → mkdir parent → marshal defaultFileConfig → write file

gitbackup validate [--config path]
  └─ handleValidateConfig → resolveConfigPath → loadConfigFile
       ├─ validate service name
       ├─ validate service-specific field values
       └─ check required environment variables
```

### Integration Points

- `buildConfig` is called from the root backup action (`main.go:37`) before any repo operations
- `fileConfigToAppConfig` (`config_file.go:127`) maps all non-migration fields to `appConfig`; migration fields remain at zero values (they are read from CLI directly at `options.go:177–181`)
- `setupBackupDir` (`backup.go:104`) is called at the end of `buildConfig` (`options.go:207`)

---

## Implementation Details

### Phase 1: Core Functionality (COMPLETED)

`fileConfig` struct (`config_file.go:38–49`) with YAML tags:

| Go field | YAML key | Type |
|---|---|---|
| `Service` | `service` | string |
| `GitHostURL` | `githost_url` | string |
| `BackupDir` | `backup_dir` | string |
| `IgnorePrivate` | `ignore_private` | bool |
| `IgnoreFork` | `ignore_fork` | bool |
| `UseHTTPSClone` | `use_https_clone` | bool |
| `Bare` | `bare` | bool |
| `GitHub` | `github` | `githubConfig` |
| `GitLab` | `gitlab` | `gitlabConfig` |
| `Forgejo` | `forgejo` | `forgejoConfig` |

Nested service configs at `config_file.go:51–63`. Migration fields deliberately excluded (`config_file.go:36–37`): `githubCreateUserMigration*` and `githubListUserMigrations` are "one-off operations better suited to CLI flags."

`defaultFileConfig` (`config_file.go:66–87`) mirrors CLI flag defaults: `service: github`, `github.repo_type: all`, `gitlab.project_visibility: internal`, `gitlab.project_membership_type: all`, `forgejo.repo_type: user`.

### Phase 2: Subcommands and Validation (COMPLETED)

**`handleInitConfig`** (`config_file.go:91–122`):
1. Resolve path → check existence (error if file exists, no overwrite)
2. `os.MkdirAll(dir, 0755)` for parent directories
3. Marshal `defaultFileConfig()` to YAML → write with mode `0644`

**`handleValidateConfig`** (`config_file.go:167–237`):
1. Load file
2. Check `cfg.Service` against `knownServices` (`main.go:23–28`): `github`, `gitlab`, `bitbucket`, `forgejo`
3. Service-specific field validation (service is `github`: `RepoType` ∈ {`all`,`owner`,`member`,`starred`}; `gitlab`: `ProjectVisibility` ∈ {`internal`,`public`,`private`}, `ProjectMembershipType` via `validGitlabProjectMembership`; `forgejo`: `RepoType` ∈ {`user`,`starred`})
4. Required env vars: `GITHUB_TOKEN` / `GITLAB_TOKEN` / `FORGEJO_TOKEN`; for bitbucket: `BITBUCKET_USERNAME` + (`BITBUCKET_TOKEN` or `BITBUCKET_PASSWORD`)
5. Collects all errors, prints as list, returns single error on failure

**`buildConfig` merge** (`options.go:134–181`): file values are base; `cCtx.IsSet(flagName)` gates each override. Flags with `Value` defaults do not trigger `IsSet` unless explicitly passed by the user — correct semantics. `github.namespaceWhitelist` is split on comma in both code paths (`options.go:161–164`, `options.go:201–203`).

### Phase 3: Potential Improvements (NOT STARTED)

- Deduplicate `--config` flag declaration (currently in `appFlags`, `init` command, and `validate` command — `options.go:15–18`, `main.go:63–66`, `main.go:75–78`)
- Add test coverage for forgejo and bitbucket validation paths
- Add test for invalid YAML input to `loadConfigFile`
- Add test that migration flags are always sourced from CLI even when a config file is present
- Fix benign double `resolveConfigPath` call in `handleValidateConfig` (`config_file.go:168–173`)
- Print validation errors to stderr instead of stdout (`config_file.go:228–230`)

---

## Key Technical Decisions

### Decision 1: `cCtx.IsSet` for merge precedence
**Context:** Must distinguish "user explicitly passed this flag" from "flag is at its default value." Standard boolean comparison can't distinguish `--ignore-fork=false` (explicit) from the default `false`.
**Implementation:** `options.go:135–181` gates every CLI override on `cCtx.IsSet(flagName)`. Only flags explicitly set on the command line overwrite the file value.
**Trade-offs:** Correct semantics; however, it creates implicit coupling — the defaults in `defaultFileConfig` must stay in sync with the `Value` fields of the corresponding CLI flags in `appFlags`. A mismatch would cause the file default to differ from the CLI default when no config file is present.

### Decision 2: Migration flags excluded from file config
**Context:** GitHub Migration API operations are one-off tasks, not regular backup config.
**Implementation:** `fileConfig` and `fileConfigToAppConfig` simply omit the five migration fields. `buildConfig` reads them unconditionally from `cCtx` regardless of whether a file was loaded (`options.go:177–181`).
**Trade-offs:** Keeps the config file focused on the repeated-use backup operation. Users running migrations must always pass flags or env vars. Documented at `config_file.go:36–37`.

### Decision 3: OS-standard config path
**Implementation:** `defaultConfigPath` calls `os.UserConfigDir()` (`config_file.go:17–23`). Results: Linux `~/.config/gitbackup/gitbackup.yml`, macOS `~/Library/Application Support/gitbackup/gitbackup.yml`, Windows `%AppData%\gitbackup\gitbackup.yml`.
**Trade-offs:** Follows platform conventions; less discoverable than `~/.gitbackup.yml` but correct for a modern CLI tool.

---

## Current State

### What's Working
- Config file load, merge, init, and validate all function correctly end-to-end
- `cCtx.IsSet` merge correctly handles flags with non-zero defaults (e.g., `github.repoType`)
- `init` refuses to overwrite an existing file
- `validate` checks service, field values, and env vars in one step
- 9 tests pass covering the main happy paths and key error cases

### Known Issues
- `handleValidateConfig` calls `resolveConfigPath` twice redundantly (`config_file.go:168–173`) — benign
- Validation errors printed to stdout, not stderr (`config_file.go:228–230`)

### Technical Debt
- `--config` flag defined in three places (`options.go:15`, `main.go:63`, `main.go:75`)
- Missing test coverage: forgejo validation, bitbucket validation, invalid YAML input, migration-flags-always-from-CLI assertion
- Implicit coupling: `defaultFileConfig` defaults must match CLI flag `Value` fields to maintain consistent no-config behaviour

---

## Future Enhancements

### High Priority
- [ ] Add test coverage for forgejo and bitbucket validation paths in `config_file_test.go`
- [ ] Add test for syntactically invalid YAML input to `loadConfigFile`

### Medium Priority
- [ ] Deduplicate `--config` flag to a single shared definition
- [ ] Print `handleValidateConfig` errors to stderr

### Low Priority / Nice to Have
- [ ] Remove redundant `resolveConfigPath` call in `handleValidateConfig`
- [ ] Add assertion test that migration flags are sourced from CLI even when a config file is loaded

---

## Testing

### Current Coverage
9 tests in `config_file_test.go`:
- `TestHandleInitConfig` — creates file, verifies defaults, errors on second call
- `TestHandleInitConfigCreatesParentDir` — parent dir creation
- `TestHandleValidateConfig` — fails when file absent; passes with valid file + env var
- `TestHandleValidateConfigInvalidService` — rejects unknown service
- `TestHandleValidateConfigMissingEnvVar` — rejects missing `GITLAB_TOKEN`
- `TestInitConfigWithConfigFile` — `buildConfig` loads file values
- `TestInitConfigCLIOverridesConfigFile` — explicit CLI flag overrides file; non-overridden fields from file
- `TestInitConfigNoConfigFile` — CLI defaults apply with no file
- `TestHandleValidateConfigInvalidRepoType` — rejects invalid `github.repo_type`

### Testing Gaps
- No test for forgejo validation (`repo_type`, `FORGEJO_TOKEN`)
- No test for bitbucket validation (`BITBUCKET_USERNAME`, `BITBUCKET_TOKEN`/`BITBUCKET_PASSWORD`)
- No test for invalid `gitlab.project_visibility` value
- No test for invalid YAML input to `loadConfigFile`
- No test for `--config` flag in the `init`/`validate` subcommand CLI wiring
- No test that migration flags are always read from CLI when a config file is present

---

## Documentation

### Current Documentation
- `README.md` documents the config file feature with a sample YAML and field descriptions
- `FAQS.md` references config file usage

### Documentation Needs
- Inline GoDoc on exported functions in `config_file.go` (currently minimal)

---

## Dependencies

### External Dependencies
- `gopkg.in/yaml.v3` — YAML marshal/unmarshal
- `github.com/spf13/afero` — filesystem abstraction (used in tests via `buildTestConfig`)

### Internal Dependencies
- `appConfig` (`config.go`) — target struct for `fileConfigToAppConfig`
- `knownServices` map (`main.go:23–28`) — used by `handleValidateConfig` for service name check
- `validGitlabProjectMembership` (`helpers.go:57`) — called from `handleValidateConfig`
- `setupBackupDir` (`backup.go:104`) — called at end of `buildConfig`

---

## Notes

**Discovered Information:**
- `defaultFileConfig` defaults must stay in sync with CLI flag `Value` fields in `appFlags` — no automated enforcement of this constraint exists
- The `init` subcommand re-declares `--config` independently rather than inheriting from root app flags; this is required by `urfave/cli/v2` subcommand design but creates duplication
- `gitlabProjectMembershipType` validation in `handleValidateConfig` uses the error message "must be all, owner, member, or starred" which correctly matches `validGitlabProjectMembership` in `helpers.go:58–64`

**Retrospective Assessment:**
- The `cCtx.IsSet` merge approach is the correct solution for CLI-flag-override-over-file semantics
- The decision to exclude migration flags from the config file is sound and well-documented
- The implicit coupling between `defaultFileConfig` and CLI `Value` fields is the main fragility risk

---

*This retrospective plan was created by analyzing existing code. Use `/start-feature yaml-config-file` to begin making improvements.*
