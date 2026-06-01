# YAML Config File - Context & Decisions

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
| `config_file.go` | Structs, path resolution, init, load, validate, conversion to appConfig |
| `config.go` | `appConfig` — runtime config struct |
| `options.go:14–18` | `--config` flag |
| `options.go:115–209` | `buildConfig` — file + CLI merge |
| `main.go:58–85` | `init` and `validate` subcommand wiring |
| `config_file_test.go` | Unit tests (9 cases) |
| `helpers.go:56–65` | `validGitlabProjectMembership` |

---

## Important Decisions

**Migration flags excluded from file config** (`config_file.go:36–37`): the five `github.*Migration*` fields are intentionally absent from `fileConfig`. They are always read from the CLI context in `buildConfig` (`options.go:177–181`). Rationale: migration operations are one-off tasks, not repeated backup config.

**`cCtx.IsSet` for override gating** (`options.go:135–181`): each CLI flag only overwrites the file-loaded value if the user explicitly passed it. Flags at their default value do not override the file. This is the correct semantics — it means `defaultFileConfig` defaults must match the CLI `Value` defaults.

**OS-standard path** (`config_file.go:17–23`): `os.UserConfigDir()` gives `~/.config/gitbackup/gitbackup.yml` (Linux), `~/Library/Application Support/gitbackup/gitbackup.yml` (macOS), `%AppData%\gitbackup\gitbackup.yml` (Windows).

---

## Gotchas & Learnings

- `--config` flag is declared three times (root app flags, `init` command, `validate` command). Changing the flag name or adding a new attribute requires updating all three sites.
- `defaultFileConfig` and the `Value:` fields in `appFlags` must stay in sync. There is no automated check. A mismatch causes no-config-file behaviour to differ from config-file-with-all-defaults behaviour.
- `handleValidateConfig` calls `resolveConfigPath` twice (`config_file.go:168–173`) — benign but confusing.
- Validation errors from `handleValidateConfig` go to stdout, not stderr (`config_file.go:228–230`).

---

*This context file was created retrospectively by analyzing existing code.*
