# Config Init & Validate Commands - Implementation Plan (Retrospective)

**Status:** Implemented (Documented Retrospectively)
**Originally Implemented:** Unknown
**Documented:** 2026-05-31
**Last Updated:** 2026-05-31

---

## Executive Summary

Two CLI subcommands — `init` and `validate` — allow users to scaffold and verify a `gitbackup.yml` config file without running a backup. `init` writes a default YAML file to the OS-standard config path (or a user-supplied path). `validate` loads the file and checks service name, service-specific field values, and required environment variables, accumulating all errors before reporting.

**Note:** This is a retrospective implementation plan created by analysing the existing codebase. The feature has already been implemented.

---

## Goals

### Primary Goals
- Let users create a valid starting config without editing raw YAML from scratch.
- Let users verify their config and env vars before running a potentially long backup.

### Success Criteria
- [x] `init` creates a well-formed `gitbackup.yml` at the default or specified path.
- [x] `init` errors if the file already exists (no silent overwrite).
- [x] `init` creates parent directories as needed.
- [x] `validate` loads the config and reports all errors at once.
- [x] `validate` checks service name against `knownServices`.
- [x] `validate` checks required environment variables per service.
- [x] `validate` checks field values (`repo_type`, `project_visibility`, etc.).
- [ ] Generated YAML includes inline comments documenting valid values.
- [ ] `validate` and the runtime `validateConfig()` share a single validation code path.
- [ ] Explicit `--config` pointing to a missing file is an error, not a silent fallback.

---

## Current Architecture

### Key Components

| File | Role |
|---|---|
| `main.go:58–85` | CLI subcommand registration for `init` and `validate` |
| `config_file.go:1–237` | All init/validate logic; `fileConfig` struct; `defaultFileConfig()`; `handleInitConfig()`; `handleValidateConfig()` |
| `config.go:4–28` | `appConfig` — runtime flat struct (distinct from `fileConfig`) |
| `options.go:115–221` | `buildConfig()` — merges file + CLI flags; `validateConfig()` — weaker runtime validation |
| `helpers.go:57–75` | `validGitlabProjectMembership()` used by validate |
| `config_file_test.go` | 9 test cases covering init and validate |

### Data Flow

**`init` command:**
```
main() → handleInitConfig(configPath)
  resolveConfigPath()            → OS default or user-supplied path
  os.Stat()                      → error if file already exists
  os.MkdirAll()                  → create parent dirs
  defaultFileConfig()            → hardcoded default struct
  yaml.Marshal()                 → YAML bytes
  os.WriteFile()                 → write to disk
```

**`validate` command:**
```
main() → handleValidateConfig(configPath)
  resolveConfigPath()
  loadConfigFile()               → fileConfig struct
  knownServices check            → invalid service name → error
  switch cfg.Service
    field value checks           → repo_type, project_visibility, etc.
    env var checks               → GITHUB_TOKEN, GITLAB_TOKEN, etc.
  collect []string errors
  print all errors (stdout)
  return sentinel error          → main() logs to stderr via log.Fatal
```

### Integration Points

- `knownServices` map (`main.go:23–28`): used by both `handleValidateConfig` and the runtime `validateConfig()` for service name lookups.
- `fileConfigToAppConfig()` (`config_file.go:127–142`): bridges `fileConfig` → `appConfig`; used by `buildConfig()` on the main backup path.
- `buildConfig()` (`options.go:115`): also calls `resolveConfigPath()` / `loadConfigFile()` — the same loading logic used by `validate`, but with silent-fallback behaviour if the file is absent.

---

## Implementation Details

### Phase 1: Core Functionality (COMPLETED)

- `defaultFileConfig()` produces a scaffold struct with sensible defaults (`service: github`, `backupDir: ~/gitbackup`, `github.repo_type: all`).
- `handleInitConfig` marshals this struct to YAML and writes it. No embedded template — field order is determined by struct declaration order + `gopkg.in/yaml.v3`.
- `handleValidateConfig` loads the file, checks the service name, then dispatches on `cfg.Service` for field and env var checks. All errors are collected into `[]string` before any output.

### Phase 2: Enhancements (COMPLETED)

- Two separate structs (`fileConfig` vs `appConfig`) keep YAML config decoupled from runtime flags, with explicit bridging in `fileConfigToAppConfig()`.
- `buildConfig()` uses `cCtx.IsSet()` to distinguish explicit CLI flags from defaults, preventing flag defaults from silently overriding config file values.
- Test coverage added for the main scenarios.

### Phase 3: Potential Improvements (NOT STARTED)

- Unify `handleValidateConfig` and `validateConfig()` so runtime validation is as thorough as explicit validation.
- Add `--force` flag to `init` for overwriting existing files.
- Emit comments in generated YAML documenting valid values for each field.
- Detect explicit `--config` paths pointing to missing files in `buildConfig()`.
- Fix double error output (stdout + stderr) for validate failures.
- Add tests for `forgejo` env var path, `bitbucket` dual-token logic, and silent-skip scenario.

---

## Key Technical Decisions

### Decision 1: Struct-driven YAML, not a template
**Context:** Simplicity; keeps valid defaults in one place (`defaultFileConfig`).
**Implementation:** `yaml.Marshal(defaultFileConfig())` — no template file, no separate asset.
**Trade-offs:** No inline comments in generated YAML; users must consult docs for valid field values. Changing output format requires struct changes.

### Decision 2: Two config representations (`fileConfig` vs `appConfig`)
**Context:** Migration flags are intentionally excluded from the YAML config (`config_file.go:36–37`).
**Implementation:** `fileConfig` is the YAML struct; `appConfig` is the runtime struct. `fileConfigToAppConfig()` bridges them.
**Trade-offs:** Explicit mapping is clear but requires keeping both structs in sync. No reverse mapping exists.

### Decision 3: Accumulate all validation errors before returning
**Context:** Better UX — users see all problems at once.
**Implementation:** `[]string` slice accumulates errors; all printed before returning a single sentinel.
**Trade-offs:** Requires reading all error output; stderr also gets a summary via `log.Fatal`.

---

## Current State

### What's Working
- `init` creates a functional starting config with correct defaults.
- `init` is idempotent-safe (refuses to overwrite).
- `validate` catches missing env vars and invalid field values across GitHub, GitLab, Bitbucket, and Forgejo.
- 9 test cases cover the primary init and validate paths.

### Known Issues
- **Double error output**: validation error details go to stdout; the sentinel error also reaches stderr via `log.Fatal` in `main.go:89`. Scripts must handle both streams.
- **Silent missing-file fallback**: `buildConfig()` silently falls back to CLI defaults if `--config` points to a missing file (`options.go:122–132`). Intentional for the no-config case, but dangerous for a typo'd explicit path.
- **Validate path called twice for path resolution**: `handleValidateConfig` calls `resolveConfigPath` at line 168 for the success message, then passes the unresolved path to `loadConfigFile` at line 173, which calls `resolveConfigPath` again. Harmless but redundant.

### Technical Debt
- `validateConfig()` in `options.go:212–220` (runtime path) does not check `github.repo_type`, `gitlab.project_visibility`, or `forgejo.repo_type`. `handleValidateConfig` does. Running a backup without first running `validate` uses weaker validation.
- `getCloneURL` reads a package-level `useHTTPSClone *bool` (`helpers.go:79`, `main.go:18`) that is never written by the new config path — a remnant of the pre-`appConfig` era.
- Generated YAML has no inline comments.

---

## Future Enhancements

### High Priority
- [ ] Unify `handleValidateConfig` and `validateConfig()` — single validation code path used by both `validate` subcommand and the main backup run.
- [ ] Detect explicit `--config path` to a non-existent file and return an error rather than silently falling back.

### Medium Priority
- [ ] Emit inline YAML comments in `init` output documenting valid values for each field.
- [ ] Fix double error output: route all validate errors to stderr only.
- [ ] Add `--force` flag to `init` to allow overwriting existing config.

### Low Priority / Nice to Have
- [ ] Add missing test coverage: `forgejo` env var path, `bitbucket` dual-token logic, explicit-path-miss silent-skip.
- [ ] Remove package-level `useHTTPSClone *bool` and thread the value through `appConfig` to `getCloneURL`.

---

## Testing

### Current Coverage
`config_file_test.go` — 9 test cases:
- `TestHandleInitConfig`: creates file, valid YAML, correct defaults, errors on second call.
- `TestHandleInitConfigCreatesParentDir`: `MkdirAll` for nested paths.
- `TestHandleValidateConfig`: missing file errors, valid config passes.
- `TestHandleValidateConfigInvalidService`: bad service name caught.
- `TestHandleValidateConfigMissingEnvVar`: missing `GITLAB_TOKEN` caught.
- `TestInitConfigWithConfigFile`: config file values flow into `appConfig` via `buildConfig`.
- `TestInitConfigCLIOverridesConfigFile`: CLI flag overrides config file value.
- `TestInitConfigNoConfigFile`: no config file → CLI flag defaults apply.
- `TestHandleValidateConfigInvalidRepoType`: bad `github.repo_type` caught.

### Testing Gaps
- `forgejo` env var validation path in `handleValidateConfig`.
- `bitbucket` dual env var logic (`BITBUCKET_TOKEN` OR `BITBUCKET_PASSWORD`).
- Explicit `--config` pointing to a missing file (silent skip in `buildConfig`).
- Double error output to stdout and stderr.

---

## Documentation

### Current Documentation
- No user-facing docs beyond flag `--help` output.

### Documentation Needs
- README section covering `init` and `validate` workflows.
- Inline YAML comments in generated config (see Future Enhancements).

---

## Dependencies

### External Dependencies
- `gopkg.in/yaml.v3` — YAML marshal/unmarshal for both `init` and `validate`.
- `github.com/urfave/cli/v2` — CLI subcommand registration.

### Internal Dependencies
- `knownServices` (`main.go:23–28`) — authoritative service list.
- `resolveConfigPath()`, `loadConfigFile()`, `fileConfigToAppConfig()` (`config_file.go`) — shared with main backup config loading.
- `validGitlabProjectMembership()` (`helpers.go:58`) — used by validate for GitLab membership field.

---

## Notes

**Discovered Information:**
- Migration flags are excluded from `fileConfig` by design (`config_file.go:36–37`).
- The two config structs (`fileConfig`, `appConfig`) are intentionally decoupled; `fileConfigToAppConfig` is the single bridge.
- `knownServices` serves a dual purpose: service name validation and default hostname lookup for `newClient()`.

**Retrospective Assessment:**
- The accumulate-all-errors pattern in `validate` is good UX.
- The split validation coverage between `handleValidateConfig` and `validateConfig()` is the most impactful tech debt — a backup run can silently proceed with invalid field values that `validate` would catch.
- Generated YAML without comments is a recurring usability complaint in similar tools; worth addressing.

---

*This retrospective plan was created by analysing existing code. Use `/start-feature config-init-validate-commands` to begin making improvements.*
