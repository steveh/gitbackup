# os-specific-config-dir-resolution — Implementation

## Entry point

`defaultConfigPath()` (`config_file.go:17–23`) delegates entirely to `os.UserConfigDir()` (Go stdlib), appends `"gitbackup/gitbackup.yml"`, and returns the result.

`resolveConfigPath(configPath string)` (`config_file.go:28–33`) is the single dispatch point. If the caller supplies a non-empty `configPath` it is returned verbatim; otherwise `defaultConfigPath()` is called.

## OS-specific paths

| OS | `os.UserConfigDir()` | Final path |
|---|---|---|
| Linux | `$XDG_CONFIG_HOME` if set, else `$HOME/.config` | `~/.config/gitbackup/gitbackup.yml` |
| macOS | `$HOME/Library/Application Support` | `~/Library/Application Support/gitbackup/gitbackup.yml` |
| Windows | `%AppData%` (roaming) | `%AppData%\gitbackup\gitbackup.yml` |

XDG compliance on Linux is inherited for free from the stdlib — no extra logic is needed.

## Call chain

`buildConfig` (`options.go:122`) calls `resolveConfigPath` with the `-config` flag value (`options.go:116`), then `os.Stat` to probe existence (`options.go:124`). If the file exists, `loadConfigFile` is called (`options.go:125`); if not, all config comes from CLI flags (`options.go:183–204`). If `resolveConfigPath` returns an error (`pathErr`), it is silently swallowed (`options.go:123`) and the code falls through to CLI-only mode with no log output.

`handleInitConfig` (`config_file.go:92`), `loadConfigFile` (`config_file.go:147`), and `handleValidateConfig` (`config_file.go:168`) each call `resolveConfigPath` independently.

## `-config` override

When `-config` is supplied, `resolveConfigPath` returns the value verbatim (`config_file.go:29–31`), bypassing OS detection. No tilde expansion or relative-path normalisation is performed. The flag is defined for the root command at `options.go:15–18` and for the `init`/`validate` subcommands at `main.go:63–67` and `main.go:75–79`.

## Double-resolve in `handleValidateConfig`

`handleValidateConfig` calls `resolveConfigPath` at `config_file.go:168` (storing the result in `path`), then passes the original `configPath` string to `loadConfigFile` at `config_file.go:173`, which calls `resolveConfigPath` again internally. The resolved `path` variable is used only for the success message. Both invocations are deterministic so the result is always correct, but it is redundant.
