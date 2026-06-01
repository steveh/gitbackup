# config-file-defaults-mirroring-cli — Implementation

## Purpose

`defaultFileConfig()` seeds a `fileConfig` struct with the same default values that `appFlags()` declares for CLI flags. The result is marshalled to YAML by `handleInitConfig` to produce the initial config file template.

## Functions

### `defaultFileConfig()` — `config_file.go:66–87`

Returns a `fileConfig` with non-zero defaults for six fields:

| Field | Value |
|---|---|
| `Service` | `"github"` |
| `GitHub.RepoType` | `"all"` |
| `GitLab.ProjectVisibility` | `"internal"` |
| `GitLab.ProjectMembershipType` | `"all"` |
| `Forgejo.RepoType` | `"user"` |
| All bools, `GitHostURL`, `BackupDir` | zero values (`false`, `""`) |

Migration fields (`githubCreateUserMigration`, etc.) are intentionally absent from `fileConfig` (`config_file.go:36–37`).

### `appFlags()` — `options.go:52–108`

CLI flag defaults for the same fields:

| Flag | `Value:` |
|---|---|
| `--github.repoType` | `"all"` (line 55) |
| `--gitlab.projectVisibility` | `"internal"` (line 93) |
| `--gitlab.projectMembershipType` | `"all"` (line 99) |
| `--forgejo.repoType` | `"user"` (line 107) |
| `--service` | none — zero string `""` |
| All bool flags | no `Value:` set — implicit `false` |

## Where `defaultFileConfig()` is called

Exactly one call site: `handleInitConfig` at `config_file.go:109`. The returned struct is marshalled to YAML and written to disk. `defaultFileConfig()` is **not** called during config loading.

`loadConfigFile` (`config_file.go:146–163`) unmarshals into a zero-value `fileConfig{}` (`config_file.go:157`). Fields absent from the YAML file resolve to Go zero values, not to `defaultFileConfig()` defaults. The init template and the actual loading behaviour disagree on what the default is for absent keys.

## Divergence between the two lists

One meaningful divergence:

- `service`: `defaultFileConfig()` sets `"github"` (`config_file.go:68`). The `--service` CLI flag has no `Value:` set (`options.go:22–24`), so it defaults to `""`. If a user creates a config file by hand and omits `service:`, the loaded value is `""`, which immediately fails `validateConfig` (`options.go:213`). The `"github"` default in `defaultFileConfig()` only appears in the generated template, not at runtime.

All other non-zero defaults match between the two lists. There is no compile-time or test-time enforcement of this invariant.

## Bug

`loadConfigFile` should pre-populate the struct with `defaultFileConfig()` before unmarshalling:

```go
// current: config_file.go:157
var cfg fileConfig
err = yaml.Unmarshal(data, &cfg)

// fix: one-line change
cfg := defaultFileConfig()
err = yaml.Unmarshal(data, &cfg)
```

Without this, a partial YAML file (e.g. one that sets only `service: gitlab`) leaves `gitlab.project_visibility` as `""` instead of `"internal"`, producing unexpected behaviour downstream.

## Test coverage

`TestHandleInitConfig` (`config_file_test.go:36–78`) checks three field values written to the template. No test asserts the full field-by-field agreement between `defaultFileConfig()` and `appFlags()`. No test covers the zero-value-struct gap in `loadConfigFile`.
