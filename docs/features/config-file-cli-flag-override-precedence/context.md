# Config File / CLI Flag Override Precedence - Context & Decisions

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

- `options.go:115–208` — `buildConfig`, the merge function
- `options.go:14–110` — CLI flag definitions with `Value` defaults
- `config_file.go:140–163` — `loadConfigFile` (YAML unmarshal)
- `config_file.go:65–91` — `fileConfigToAppConfig` (mapper)
- `config_file.go:30–64` — `fileConfig` struct (YAML-loadable fields)
- `config.go` — `appConfig` struct
- `main.go:45` — `buildConfig` call site
- `config_file_test.go` — merge tests

---

## Important Decisions

**`cCtx.IsSet()` as merge guard:** urfave/cli v2 cannot distinguish "flag not passed" from "flag passed with its default value" by value alone. `IsSet()` returns true only when the flag was explicitly provided. All twelve mergeable fields in Branch A are guarded by `IsSet`.

**Migration flags always from CLI:** `fileConfig` simply does not contain migration fields. In Branch A they are read unconditionally from the CLI context (no `IsSet` guard). Intentional — these are invocation-specific.

**`fileConfig` subset struct:** Enforces the YAML/CLI boundary at the type level. The mapper `fileConfigToAppConfig` makes the conversion explicit.

**`setupBackupDir` called post-merge:** `c.backupDir` in the returned `appConfig` is always the fully-resolved path including the githost suffix — not the raw user-provided value.

---

## Gotchas & Learnings

- **YAML absent-key bug:** `loadConfigFile` uses `var cfg fileConfig` (zero-initialized) before unmarshal. A partial YAML file produces empty strings for absent keys, not the CLI defaults. `defaultFileConfig()` already exists and would fix this with a one-line change to `loadConfigFile`.
- **Booleans cannot be reset to `false` via CLI:** If the config file sets `bare: true`, there is no CLI flag to override it back to `false` for one invocation. urfave/cli v2 has no negation-flag pattern built in.
- **`IsSet` returns true for env vars too:** urfave/cli v2 marks a flag as `IsSet` when its value comes from an environment variable. A service env var with a conflicting config file value would silently win.
- **`github.namespaceWhitelist = ""` cannot clear a YAML whitelist:** The `len(ns) == 0` guard skips the assignment, leaving the config-file whitelist intact even if the user passes an empty string on the CLI.

---

*This context file was created retrospectively by analyzing existing code.*
