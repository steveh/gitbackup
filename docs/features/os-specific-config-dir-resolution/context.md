# os-specific-config-dir-resolution — Context

## What it does

Locates the gitbackup config file by delegating to `os.UserConfigDir()` and appending `"gitbackup/gitbackup.yml"`. All OS differences (XDG on Linux, `Library/Application Support` on macOS, `%AppData%` on Windows) are handled by the stdlib — the application code has no platform-specific branches.

## Known issues

**Silent fallback when `os.UserConfigDir()` fails** (`options.go:123`): if `$HOME` is unset on Linux/macOS or `%AppData%` is unset on Windows, `defaultConfigPath` returns an error. `buildConfig` ignores it (`pathErr` is discarded) and falls through to CLI-only mode. The operator receives no warning.

**No tilde expansion for the `-config` flag**: a value like `~/.config/gitbackup/gitbackup.yml` is opened literally. `os.Open` does not expand `~`. There is no guard or error message.

**`gitbackup init` produces an incomplete config**: the generated template has an empty `backup_dir`. The `init` subcommand's `Usage` string (`main.go:61`) does not mention that the file must be edited before use.

## Test coverage

No test calls `defaultConfigPath()` without a pre-supplied path. The XDG/fallback/error paths are not covered. `os.UserConfigDir()` is never exercised with a controlled `$HOME` or `$XDG_CONFIG_HOME` in any test.
