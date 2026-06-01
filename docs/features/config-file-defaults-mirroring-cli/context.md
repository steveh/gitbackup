# config-file-defaults-mirroring-cli — Context

## Why it exists

When a user runs `gitbackup init` to generate a starter config file, the written YAML must reflect the same defaults the application would use from the CLI. `defaultFileConfig()` centralises those defaults so the template is produced programmatically rather than as a hardcoded string.

## Why the two lists are separate

`appFlags()` returns urfave/cli flag definitions, which are CLI-framework objects. `defaultFileConfig()` returns a struct that can be marshalled to YAML. There is no shared source of truth — the two must be kept in sync manually.

## Consequence of the current design

Users who hand-write a partial config file without running `gitbackup init` will get Go zero values for absent fields, not the values shown in the template. This gap is invisible unless the user inspects `loadConfigFile` source.
