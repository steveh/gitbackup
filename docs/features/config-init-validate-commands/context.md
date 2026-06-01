# Config Init & Validate Commands - Context & Decisions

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

| File | Lines | Purpose |
|---|---|---|
| `main.go` | 58–85 | CLI subcommand registration (`init`, `validate`) |
| `config_file.go` | 1–237 | All init/validate logic; `fileConfig` struct; `defaultFileConfig()`; `handleInitConfig()`; `handleValidateConfig()` |
| `config.go` | 4–28 | `appConfig` runtime struct |
| `options.go` | 115–221 | `buildConfig()`, `validateConfig()` (runtime validation) |
| `helpers.go` | 57–75 | `validGitlabProjectMembership()` used by validate |
| `config_file_test.go` | 1–234 | 9 test cases |

---

## Important Decisions

**Two config structs by design:** `fileConfig` (YAML-facing) and `appConfig` (runtime) are intentionally separate. Migration flags must not appear in the config file (`config_file.go:36–37`). `fileConfigToAppConfig()` is the only bridge.

**`cCtx.IsSet()` for flag precedence:** `buildConfig()` uses `IsSet()` rather than checking for zero values, so CLI flags only override the config file when explicitly provided by the user. This prevents flag defaults from silently clobbering file values.

**Accumulate-all-errors in validate:** `handleValidateConfig()` collects all problems into `[]string` before printing — intentional UX choice so users see everything at once.

---

## Gotchas & Learnings

- **Double error output:** Validate errors are printed to stdout inside `handleValidateConfig`, then the sentinel error `"config validation failed"` also reaches stderr via `log.Fatal` in `main.go:89`. Scripts must handle both streams.
- **Silent missing-file fallback:** `buildConfig()` at `options.go:122–132` silently falls back to CLI defaults if the resolved config path does not exist. An explicit `--config /wrong/path` also silently falls back — no error.
- **Split validation coverage:** `handleValidateConfig()` checks `repo_type`, `project_visibility`, `forgejo.repo_type`, and all env vars. The runtime `validateConfig()` (`options.go:212–220`) only checks `gitlabProjectMembershipType`. A backup run without first running `validate` uses weaker validation.
- **Path double-resolution:** `handleValidateConfig` resolves the path at line 168 for the success message, then passes the original unresolved path to `loadConfigFile()` at line 173, which resolves it again. Harmless.
- **Package-level `useHTTPSClone *bool`** (`main.go:18`, `helpers.go:79`): `getCloneURL` reads this package-level var rather than `appConfig.useHTTPSClone`. Pre-`appConfig` remnant; not wired to the new config path.

---

*This context file was created retrospectively by analysing existing code.*
