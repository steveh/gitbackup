# Multi-Service Custom Host - Implementation Plan (Retrospective)

**Status:** Implemented (Documented Retrospectively)
**Originally Implemented:** Unknown
**Documented:** 2026-05-31
**Last Updated:** 2026-05-31

---

## Executive Summary

Allows users to target self-hosted or enterprise instances of any supported service (GitHub Enterprise, self-hosted GitLab, self-hosted Forgejo, self-hosted Bitbucket) by supplying a custom host URL. The URL is used in two places: constructing the service API client and determining the backup directory path on disk.

**Note:** This is a retrospective implementation plan created by analyzing the existing codebase. The feature has already been implemented.

---

## Goals

### Primary Goals
- Allow GitHub Enterprise Server targets (custom `BaseURL` on the go-github client)
- Allow self-hosted GitLab targets (custom base URL with `/api/v4/` appended automatically)
- Allow self-hosted Forgejo targets (custom URL instead of the `codeberg.org` default)
- Allow self-hosted Bitbucket targets (custom API base URL)
- Segregate backups per host in the backup directory (`~/.gitbackup/<host>/`)

### Success Criteria
- [x] `--githost.url` CLI flag accepted by the backup command
- [x] `githost_url` YAML config file key supported
- [x] `parseGitHostURL` parses and mutates the URL per-service (GitLab only appends `/api/v4/`)
- [x] All four service clients accept and apply the parsed URL
- [x] `setupBackupDir` uses the custom host's hostname when deriving the backup path
- [x] GitHub Enterprise and GitLab custom-host paths covered by tests
- [x] Forgejo custom-host path covered by tests
- [ ] Bitbucket custom-host client path covered by tests (gap — see below)
- [ ] URL validation (scheme, hostname presence) returns a user-friendly error instead of `log.Fatal`

---

## Current Architecture

### Key Components

| File | Role |
|---|---|
| `options.go:26–28` | Declares `--githost.url` CLI flag |
| `config_file.go:40` | YAML field `githost_url` |
| `config_file.go:130` | Maps YAML field into `appConfig.gitHostURL` |
| `options.go:139–140, 185` | Merges flag into `appConfig.gitHostURL` |
| `client.go:92–109` | `parseGitHostURL` — parses the string, appends `/api/v4/` for GitLab |
| `client.go:75–90` | `newClient` — dispatches to per-service constructors |
| `client.go:111–126` | `newGitHubClient` — sets `client.BaseURL` if URL provided |
| `client.go:152–170` | `newGitLabClient` — passes URL via `gitlab.WithBaseURL` option |
| `client.go:172–204` | `newBitbucketClient` — calls `client.SetApiBaseURL` if URL provided |
| `client.go:206–226` | `newForgejoClient` — uses URL string directly; falls back to `https://codeberg.org` |
| `backup.go:104–134` | `setupBackupDir` — extracts hostname from URL for backup path segregation |
| `main.go:23–28` | `knownServices` map — default public hostnames per service |
| `backup_test.go:141–246` | Tests for `setupBackupDir` covering all services and custom-URL variants |
| `client_test.go:14–63` | Tests for `newClient` covering GitHub Enterprise and custom GitLab/Forgejo URLs |

### Data Flow

```
CLI flag --githost.url / YAML githost_url
    ↓
buildConfig() (options.go:115–208)
    → appConfig.gitHostURL (string)
    ↓
setupBackupDir() (backup.go:104–134)
    → extracts u.Host from URL → backup path = <backupDir>/<host>/
    ↓
newClient(service, gitHostURL) (client.go:75)
    → parseGitHostURL(gitHostURL, service) → *url.URL (nil if empty)
        • GitLab only: appends /api/v4/ via ResolveReference
    → per-service constructor receives *url.URL
        • github: client.BaseURL = parsed URL
        • gitlab: gitlab.WithBaseURL(parsed.String())
        • bitbucket: client.SetApiBaseURL(*parsed)
        • forgejo: uses parsed.String() or defaults to "https://codeberg.org"
```

### Integration Points

- `yaml-config-file` — `githost_url` is a first-class YAML config key (`config_file.go:40`)
- `git-repository-clone-backup` — `newClient` is called from `main.go:45` with the resolved URL
- `config-init-validate-commands` — the default `gitbackup.yml` scaffold leaves `githost_url` empty; `validate` does not check URL format

---

## Implementation Details

### Phase 1: Core Functionality (COMPLETED)

- `--githost.url` flag added to `appFlags()` (`options.go:26`)
- `parseGitHostURL` introduced to centralise URL parsing and GitLab path mutation (`client.go:92–109`)
- All four `new*Client` constructors accept a `*url.URL` parameter and apply it when non-nil
- `setupBackupDir` extracts `u.Host` from the custom URL to segregate backups by hostname

### Phase 2: Config File Support (COMPLETED)

- `githost_url` added to YAML schema (`config_file.go:40`)
- Mapped through `fileConfigToAppConfig` (`config_file.go:130`)
- `buildConfig` respects CLI-over-config-file precedence (`options.go:139–140`)

### Phase 3: Potential Improvements (NOT STARTED)

- Add URL validation (scheme required, hostname non-empty) with a user-friendly error rather than `log.Fatalf`
- Add Bitbucket custom-host test coverage
- Expose Forgejo fallback URL (`https://codeberg.org`) as a named constant rather than an inline string (`client.go:213`)
- `validateConfig` (`options.go:212`) does not validate `gitHostURL` format; a malformed URL currently causes a `panic` in `setupBackupDir` (`backup.go:110`)

---

## Key Technical Decisions

### Decision 1: Centralised `parseGitHostURL` with per-service mutation

**Context:** GitLab's Go SDK requires the full API base URL including `/api/v4/`; other SDKs do not. Rather than putting the path-append logic in each constructor, `parseGitHostURL` handles it once.

**Implementation:** `client.go:92–109` — checks `service == "gitlab"` and calls `ResolveReference` to append the API path.

**Trade-offs:** Clean separation, but means `parseGitHostURL` has service-specific knowledge. Adding a new service with a different API path convention requires editing this function.

### Decision 2: Forgejo falls back to `https://codeberg.org` rather than requiring a URL

**Context:** Codeberg is the canonical public Forgejo instance. Requiring users to always specify the URL would be a regression for the common case.

**Implementation:** `client.go:213` — `url := "https://" + knownServices["forgejo"]` used when `gitHostURLParsed == nil`.

**Trade-offs:** The string `"https://"` is concatenated with the `knownServices` value, which is inconsistent with how other services handle the absence of a custom URL (they simply pass `nil` to their SDK). The URL is also not the same object that `setupBackupDir` uses — `setupBackupDir` reads `knownServices["forgejo"]` directly (`backup.go:115`), so the two stay in sync if the map value changes.

### Decision 3: Backup directory keyed on hostname, not service name

**Context:** A user might run backups from both `github.com` and `company.github.com`. Using the service name (`github`) as the directory key would merge them.

**Implementation:** `setupBackupDir` extracts `u.Host` when a custom URL is present; otherwise falls back to `knownServices[service]` (`backup.go:108–116`).

**Trade-offs:** Correct and intuitive. No known issues.

---

## Current State

### What's Working
- All four services support custom host URLs end-to-end
- Backup directory segregation by hostname works and is tested
- GitHub Enterprise and GitLab custom-host API client construction tested in `client_test.go`
- Forgejo custom-host tested in both `client_test.go` and `backup_test.go`
- YAML config and CLI flag both populate `gitHostURL`

### Known Issues
- A malformed `gitHostURL` causes a `panic` in `setupBackupDir` (`backup.go:110`) rather than a clean error — the `url.Parse` error is assigned to `err` but the function panics unconditionally on the next line without first checking `err != nil`. (Actually: `panic(err)` is called on `err` which will be `nil` for most valid URLs; `url.Parse` rarely errors for malformed input — it will succeed on many garbage strings. The real risk is an empty host after parsing.)
- Bitbucket custom-host client construction (`client.go:200–202`) is not covered by any test.
- `validateConfig` (`options.go:212–221`) does not validate `gitHostURL` — a URL with no scheme or host silently produces an incorrect backup path.

### Technical Debt
- `client.go:213`: `"https://" + knownServices["forgejo"]` — hardcoded scheme concatenation. Should use `(&url.URL{Scheme: "https", Host: knownServices["forgejo"]}).String()` or a named constant.
- `parseGitHostURL` `log.Fatalf` on parse error (`client.go:100`) exits without a stack trace or context about which flag triggered the problem.
- No URL format validation in `validateConfig` or `handleValidateConfig`.

---

## Future Enhancements

### High Priority
- [ ] Add URL validation in `validateConfig`: check scheme is `http` or `https`, host is non-empty
- [ ] Add Bitbucket custom-host test in `client_test.go`

### Medium Priority
- [ ] Replace `log.Fatalf` in `parseGitHostURL` with a returned error propagated to the CLI
- [ ] Expose Forgejo default URL as a named constant (or derive from `knownServices` consistently)

### Low Priority / Nice to Have
- [ ] Warn the user if a custom GitHub URL lacks `/api/v3/` (common GitHub Enterprise misconfiguration)
- [ ] Support `GITHOST_URL` environment variable as an alternative to the flag/config for CI use

---

## Testing

### Current Coverage

| Test | File | What it covers |
|---|---|---|
| `TestNewClient` | `client_test.go:14–63` | GitHub default, GitHub Enterprise URL, GitLab default, GitLab custom URL (`/api/v4/` append), Bitbucket default, Forgejo default, Forgejo custom URL |
| `TestSetupBackupDir` | `backup_test.go:141–246` | All four services, default and custom URLs, with and without explicit backup root |

### Testing Gaps
- Bitbucket custom-host client construction — `newClient("bitbucket", customURL)` is not tested; only `newClient("bitbucket", "")` is exercised in `TestNewClient`
- `parseGitHostURL` with an empty-host URL (e.g. `"not-a-url"`) — no test for the error/panic path
- End-to-end: no test verifies that a custom-URL client actually hits the correct host during a clone operation

---

## Documentation

### Current Documentation
- `--githost.url` flag usage string: `"DNS of the custom Git host"` (`options.go:27`) — slightly misleading; it accepts a full URL, not just a hostname
- README not reviewed as part of this discovery

### Documentation Needs
- The usage string for `--githost.url` should say "Full URL of the custom Git host (e.g. https://github.mycompany.com)"
- A README section or config file comment explaining per-service behaviour (GitLab auto-appends `/api/v4/`; Forgejo defaults to codeberg.org)

---

## Dependencies

### External Dependencies
- `github.com/google/go-github/v34/github` — `client.BaseURL` field accepts `*url.URL`
- `github.com/xanzy/go-gitlab` — `gitlab.WithBaseURL` client option
- `github.com/ktrysmt/go-bitbucket` — `client.SetApiBaseURL(*url.URL)`
- `codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2` — URL passed as first arg to `forgejo.NewClient`
- `net/url` — standard library URL parsing

### Internal Dependencies
- `yaml-config-file` — `githost_url` YAML key
- `git-repository-clone-backup` — consumes `appConfig.gitHostURL` via `newClient` and `setupBackupDir`
- `config-init-validate-commands` — scaffolds empty `githost_url` in `init`; `validate` does not check it

---

## Notes

**Discovered Information:**
- `knownServices` (`main.go:23–28`) serves dual purpose: service validation and default hostname lookup. It is the single source of truth for public host defaults.
- GitLab is the only service requiring the API path suffix. All others use the base URL directly.
- `setupBackupDir` and `newForgejoClient` independently handle the "no custom URL" case for Forgejo but derive the same hostname from `knownServices["forgejo"]`.

**Retrospective Assessment:**
- The design is clean and consistent across services. The `parseGitHostURL` centralisation is a good pattern.
- The Forgejo client construction is the odd one out — it builds a URL string rather than receiving a nil and using an SDK default, because the Forgejo SDK requires a URL at construction time.
- The flag usage string (`"DNS of the custom Git host"`) is a minor UX friction point.

---

*This retrospective plan was created by analyzing existing code. Use `/start-feature multi-service-custom-host` to begin making improvements.*
