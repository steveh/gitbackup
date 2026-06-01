# os-specific-config-dir-resolution — Tasks

## Bugs

1. **`pathErr` silently swallowed in `buildConfig`** (`options.go:123`): add `log.Printf("warning: could not determine default config path: %v", pathErr)` before the fallthrough to CLI-only mode.

2. **Double `resolveConfigPath` in `handleValidateConfig`** (`config_file.go:168,173`): `loadConfigFile` is called with the original `configPath` string instead of the already-resolved `path`. Pass `path` directly or refactor `loadConfigFile` to accept a pre-resolved path.

## Missing test coverage

3. **`defaultConfigPath()` with controlled env vars**: test Linux XDG path (`XDG_CONFIG_HOME` set), fallback path (`XDG_CONFIG_HOME` unset, `HOME` set), and error path (`HOME` unset).

4. **`os.UserConfigDir()` failure path in `buildConfig`**: unset `HOME` and verify the function falls through to CLI-only mode (and, after fix #1, emits a warning).

5. **`-config` flag with a leading `~/`**: verify current behaviour and add a guard or error message if the path is not found due to unexpanded tilde.

## Observability / UX

6. **`gitbackup init` usage string** (`main.go:61`): note that `backup_dir` must be set before the first run.

7. **Tilde expansion**: either expand a leading `~/` in the `-config` value or emit a clear error explaining that shell expansion is required.
