# config-file-defaults-mirroring-cli — Tasks

## Bug fix

1. **Apply `defaultFileConfig()` as base in `loadConfigFile`** (`config_file.go:157`). Change `var cfg fileConfig` to `cfg := defaultFileConfig()` before `yaml.Unmarshal`. This makes absent YAML keys resolve to documented defaults instead of Go zero values. Fixes silent empty-string fields for `githubRepoType`, `gitlabProjectVisibility`, `gitlabProjectMembershipType`, `forgejoRepoType`, and `service`.

## Tests

2. Add a test that loads a partial YAML (e.g. only `service: gitlab`) and asserts that omitted fields (`github.repo_type`, `gitlab.project_visibility`, etc.) receive the correct non-zero defaults, not empty strings.

3. Add a test that calls both `defaultFileConfig()` and `appFlags()` and asserts field-by-field agreement on all non-zero defaults, to prevent silent divergence when a new flag is added.

## Documentation

4. Add a comment above `defaultFileConfig()` (`config_file.go:66`) stating that `loadConfigFile` must use this function as the unmarshal base, and that any new CLI flag default must be mirrored here.
