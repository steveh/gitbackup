# runtime-config-validation — Context

## Why it exists

`handleValidateConfig` (the `validate` subcommand) validates a config file on disk before a run. `validateConfig` catches the same basic errors at the point of actual execution, so that a user who skips the `validate` subcommand still gets a clear error on the first thing that would fail rather than a cryptic API error or silent misbehaviour.

## Why it validates less than `handleValidateConfig`

`validateConfig` operates on `appConfig`, which has already been built and merged. Token env vars are read later during client construction (not stored in `appConfig`). Validating tokens here would require reading env vars a second time or restructuring client construction to be deferred. The current design accepts that token errors are fatal at client construction time.

## Why `gitlabProjectMembershipType` is checked for all services

The check was written without a service guard. For non-GitLab services the flag has a default value (`"all"`) that passes the check, so the unconditional check is harmless in the common case. It would only cause a false rejection if a non-GitLab user explicitly passed an invalid `--gitlab.projectMembershipType` value, which is unlikely.
