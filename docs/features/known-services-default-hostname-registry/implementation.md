# Known Services Default Hostname Registry - Implementation Plan (Retrospective)

**Status:** Implemented (Documented Retrospectively)
**Originally Implemented:** Unknown
**Documented:** 2026-05-31
**Last Updated:** 2026-05-31

---

## Executive Summary

`knownServices` (`main.go:23–28`) is a package-level `var` map from service identifier string to canonical public hostname. It serves two purposes: it is the authoritative enumeration of valid service names (used by both validation paths) and the source of default hostnames when no custom `--githost.url` is provided (used by directory setup and Forgejo client construction).

**Note:** This is a retrospective implementation plan created by analyzing the existing codebase. The feature has already been implemented.

---

## Goals

### Primary Goals

- Provide the single source of truth for valid service identifiers (`github`, `gitlab`, `bitbucket`, `forgejo`).
- Provide default hostnames for backup directory naming and Forgejo client URL construction when no custom host is configured.

### Success Criteria

- [x] `validateConfig` rejects unknown service names using the map
- [x] `handleValidateConfig` (validate subcommand) rejects unknown service names
- [x] `setupBackupDir` uses the map for default hostname-based directory naming
- [x] `newForgejoClient` uses the map for its default base URL
- [ ] Validation error messages are generated dynamically from map keys
- [ ] `setupBackupDir` guards against empty `gitHost` string from unknown service
- [ ] `validateConfig` runs before `setupBackupDir` to prevent phantom directory creation

---

## Current Architecture

### Key Components

| File | Lines | Role |
|---|---|---|
| `main.go` | 23–28 | Map definition — single source of truth |
| `backup.go` | 104–134 | `setupBackupDir` — hostname lookup for directory naming |
| `options.go` | 212–215 | `validateConfig` — service name existence check |
| `config_file.go` | 181–183 | `handleValidateConfig` — service name existence check (validate subcommand) |
| `client.go` | 213 | `newForgejoClient` — only place map is accessed by a specific hard-coded key |

### Data Flow

```
User provides --service <name>

  validateConfig (options.go:213)
    knownServices[c.service] → bool (key existence check only; value unused)

  handleValidateConfig (config_file.go:181)
    knownServices[cfg.Service] → bool (same check; accumulates errors)

  setupBackupDir (backup.go:115)
    if githostURL != "" → use url.Parse(githostURL).Host
    else               → gitHost = knownServices[*service]
    → mkdir ~/.gitbackup/<gitHost>/<namespace>

  newForgejoClient (client.go:213)
    if gitHostURLParsed != nil → url = gitHostURLParsed.String()
    else                       → url = "https://" + knownServices["forgejo"]
```

Other service clients (`newGitHubClient`, `newGitLabClient`, `newBitbucketClient`) receive a `*url.URL` that is `nil` when no custom host is set and pass `nil` directly to their SDKs, which use their own built-in defaults. Forgejo's SDK requires an explicit base URL and has no built-in default, so the application must supply one.

### Integration Points

- `validateConfig` (`options.go:207–215`) — called from `buildConfig`; acts as the service-name gatekeeper for CLI entry.
- `handleValidateConfig` (`config_file.go:167–237`) — called from the `validate` subcommand; parallel validation for the config-file path.
- `setupBackupDir` (`backup.go:104–134`) — called from `buildConfig` (line 207) **before** `validateConfig` is called from `main.go:40`, creating a window where an invalid service can cause directory creation.
- `newForgejoClient` (`client.go:207–226`) — the only client that pulls a specific key from the map at client-construction time.

---

## Implementation Details

### Phase 1: Core Functionality (COMPLETED)

```go
// main.go:23–28
var knownServices = map[string]string{
    "github":    "github.com",
    "gitlab":    "gitlab.com",
    "bitbucket": "bitbucket.org",
    "forgejo":   "codeberg.org",
}
```

A `var` (Go maps cannot be `const`). No write path exists outside the declaration.

**Validation consumers** check only key existence:

```go
// options.go:213
if _, ok := knownServices[c.service]; !ok {
    return errors.New("please specify the git service type: github, gitlab, bitbucket, forgejo")
}

// config_file.go:181–183
if _, ok := knownServices[cfg.Service]; !ok {
    errors = append(errors, fmt.Sprintf("invalid service: %q ...", cfg.Service))
}
```

**Directory naming** (`backup.go:115`) falls back to the map value when no custom URL is set.

**Forgejo client** (`client.go:213`) constructs its base URL from the map value via string concatenation.

### Phase 2: Enhancements (COMPLETED)

- Custom `--githost.url` takes full precedence over the registry default in both `setupBackupDir` and `newForgejoClient`.

### Phase 3: Potential Improvements (NOT STARTED)

See Future Enhancements.

---

## Key Technical Decisions

### Decision 1: Dual-purpose map (enum + hostname table)

**Context:** Rather than maintaining a separate list of valid service names and a separate hostname mapping, a single map serves both.
**Implementation:** `main.go:23–28`. Validation callers discard the value; directory/client callers use it.
**Trade-offs:** DRY for simple cases. But adding a new service requires consistent edits to the map, `newClient` (`client.go:78–89`), and `getRepositories` (`repositories.go:53–79`) with no compile-time enforcement.

### Decision 2: Forgejo requires explicit URL; others use SDK defaults

**Context:** GitHub/GitLab/Bitbucket SDKs have built-in default URLs. Forgejo's SDK (`code.gitea.io/sdk/gitea`) requires an explicit non-empty base URL.
**Implementation:** `newForgejoClient` (`client.go:213`) constructs `"https://" + knownServices["forgejo"]`; all other clients pass `nil` for no custom URL.
**Trade-offs:** Works correctly. The string concatenation is slightly fragile compared to `url.URL` construction but the map value `"codeberg.org"` is stable.

### Decision 3: `setupBackupDir` called before `validateConfig`

**Context:** `buildConfig` (`options.go:207`) calls `setupBackupDir` as part of config assembly. `validateConfig` is called separately from `main.go:40` after `buildConfig` returns.
**Trade-offs:** If an unknown service is specified without a custom URL, `knownServices[*service]` returns `""` and `setupBackupDir` calls `MkdirAll` on `~/.gitbackup/` bare before the error is surfaced. Correct behaviour would call `validateConfig` first.

---

## Current State

### What's Working

- All four services have valid map entries.
- Both validation paths correctly gate on map key existence.
- `setupBackupDir` correctly uses the map for default hostname derivation.
- Forgejo client correctly falls back to `codeberg.org` when no custom URL is set.
- Custom host override consistently takes precedence in all consumers.

### Known Issues

- `setupBackupDir` is called before `validateConfig`; an invalid service with no custom URL silently creates `~/.gitbackup/` before the error is reported (`options.go:207` vs `main.go:40`).
- If `knownServices[*service]` returns `""` (invalid service or future map removal), `setupBackupDir` creates a bare backup root directory without a host segment and does not error.
- Error messages in `options.go:214` and `config_file.go:182` hard-code the service list as a string; adding a fifth service to the map will not update those messages automatically.

### Technical Debt

- Forgejo URL construction uses string concatenation (`client.go:213`) rather than `url.URL` struct construction — minor but inconsistent with idiomatic Go URL building.
- No compile-time enforcement that all three extension points (`knownServices`, `newClient`, `getRepositories`) stay in sync when a new service is added.

---

## Future Enhancements

### High Priority

- [ ] Move `validateConfig` call before `setupBackupDir` in `buildConfig`, or add an empty-`gitHost` guard in `setupBackupDir` (`backup.go:115`), to prevent phantom directory creation on invalid service names.

### Medium Priority

- [ ] Generate validation error messages dynamically from `maps.Keys(knownServices)` to avoid stale messages when services are added (`options.go:214`, `config_file.go:182`).
- [ ] Replace `"https://" + knownServices["forgejo"]` with `(&url.URL{Scheme: "https", Host: knownServices["forgejo"]}).String()` (`client.go:213`).

### Low Priority / Nice to Have

- [ ] Introduce a compile-time check (e.g. a test) that validates `knownServices`, `newClient`, and `getRepositories` all enumerate the same service names.

---

## Testing

### Current Coverage

- No dedicated unit test for `knownServices` itself.
- `validateConfig` is exercised indirectly through CLI integration tests and `TestBackup` family.
- `handleValidateConfig` has no explicit test for the invalid-service branch.

### Testing Gaps

- No test asserting that an unknown service is rejected by `validateConfig`.
- No test asserting that `handleValidateConfig` rejects an unknown service.
- No test for the `setupBackupDir` empty-`gitHost` edge case.
- No test verifying the Forgejo fallback URL is `https://codeberg.org`.

---

## Documentation

### Current Documentation

- README lists supported services but does not reference the map or its role.

### Documentation Needs

- Contributor guide note: adding a new service requires updating `knownServices`, `newClient`, and `getRepositories` together.

---

## Dependencies

### External Dependencies

- None. Pure Go standard library and the Forgejo SDK's URL requirement.

### Internal Dependencies

- `setupBackupDir` (`backup.go:104–134`)
- `validateConfig` (`options.go:207–215`)
- `handleValidateConfig` (`config_file.go:167–237`)
- `newForgejoClient` (`client.go:207–226`)

---

## Notes

**Discovered Information:**
- The map is a `var` with no write path outside its declaration — effectively constant.
- `setupBackupDir` is called before `validateConfig`; the ordering issue can cause phantom directory creation.
- The map serves as the only enumeration of valid service identifiers; there is no separate type alias or constant set.

**Retrospective Assessment:**
- Simple and effective for four services.
- The dual-purpose design (enum + hostname) starts showing friction as new services are considered.
- The validation ordering issue is a latent bug, not a theoretical one — it fires today on any typo in `--service`.

---

*This retrospective plan was created by analyzing existing code. Use `/start-feature known-services-default-hostname-registry` to begin making improvements.*
