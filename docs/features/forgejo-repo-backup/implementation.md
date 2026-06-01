# Forgejo Repo Backup - Implementation Plan (Retrospective)

**Status:** Implemented (Documented Retrospectively)
**Originally Implemented:** Unknown
**Documented:** 2026-05-31
**Last Updated:** 2026-05-31

---

## Executive Summary

Backs up repositories from a Forgejo (or Codeberg) instance to local disk. The feature covers token authentication via `FORGEJO_TOKEN`, client construction against a configurable host URL (defaulting to `https://codeberg.org`), paginated listing of owned or starred repositories, fork filtering, and HTTPS/SSH clone URL selection. It integrates with the shared clone orchestration, concurrent worker pool, and backup directory layout used by all providers.

**Note:** This is a retrospective implementation plan created by analysing the existing codebase.

---

## Goals

### Primary Goals
- Authenticate to a Forgejo instance using a personal access token
- List the authenticated user's repositories (owned and/or starred)
- Clone or update each repository into the standard backup directory layout
- Support self-hosted Forgejo instances via `--githost.url`

### Success Criteria
- [x] Token auth via `FORGEJO_TOKEN` env var
- [x] Client construction with configurable base URL (default `https://codeberg.org`)
- [x] Paginated listing of `user` repos via `ListMyRepos`
- [x] Paginated listing of `starred` repos via `SearchRepos(StarredByUserID)`
- [x] Fork filtering (`--ignore-fork`)
- [x] HTTPS and SSH clone URL selection
- [x] Config file support (`forgejo.repo_type`)
- [x] Config validation rejects unknown `repo_type` and missing `FORGEJO_TOKEN`
- [ ] Organisation repository listing (not implemented)
- [ ] Dedicated unit tests for `getForgejoRepositories` branches
- [ ] Forgejo-specific `newClient` test for URL and token correctness

---

## Current Architecture

### Key Components

| File | Role |
|---|---|
| `forgejo.go` | `getForgejoRepositories`, `paginateForgejoRepositories` |
| `client.go:206–227` | `newForgejoClient` — token auth, URL resolution, SDK client construction |
| `repositories.go:73–78` | Dispatch: type-asserts `interface{}` client and calls `getForgejoRepositories` |
| `helpers.go:45–51` | `getUsername` Forgejo branch — calls `GetMyUserInfo()` |
| `config.go:27` | `forgejoRepoType string` field on `appConfig` |
| `config_file.go:61–63` | `forgejoConfig { RepoType string }` YAML struct |
| `config_file.go:83–85` | Default `repo_type: user` in `defaultFileConfig` |
| `config_file.go:127–141` | `fileConfigToAppConfig` maps YAML → appConfig |
| `config_file.go:198–201` | Validates `forgejo.repo_type` (only `user`/`starred` accepted) |
| `config_file.go:221–224` | Validates `FORGEJO_TOKEN` presence when service is `forgejo` |
| `options.go:102–109` | `--forgejo.repoType` CLI flag, default `user` |
| `options.go:172–174` | Config file override path for `forgejo.repoType` |
| `main.go:27` | `knownServices["forgejo"] = "codeberg.org"` |
| `repositories_test.go:265–308` | Two integration-style tests for `getForgejoRepositories` |
| `backup_test.go:152–233` | `setupBackupDir` tests include Forgejo host cases |
| `client_test.go:50–55` | Smoke test: `newClient("forgejo", ...)` returns `*forgejo.Client` |

### Data Flow

```
CLI args / YAML config
        │
        ▼
buildConfig (options.go)
  └─ forgejoRepoType → appConfig.forgejoRepoType
        │
        ▼
newClient("forgejo", gitHostURL) → newForgejoClient (client.go:206)
  1. FORGEJO_TOKEN from env  (fatal if absent)
  2. Base URL: "https://" + knownServices["forgejo"]  OR  gitHostURLParsed.String()
  3. forgejo.NewClient(url, SetToken(token), SetForgejoVersion(""))
  4. Side effect: sets global gitHostToken = forgejoToken
        │
        ▼
handleGitRepositoryClone (git_repository_clone.go)
  ├─ getUsername → helpers.go → client.GetMyUserInfo().Login
  └─ getRepositories → repositories.go → getForgejoRepositories
        │
        ▼
getForgejoRepositories (forgejo.go)
  ├─ "user" / "" → paginateForgejoRepositories(ListMyRepos)
  └─ "starred"   → GetMyUserInfo (for user ID)
                  → paginateForgejoRepositories(SearchRepos(StarredByUserID))
        │
        ▼
paginateForgejoRepositories
  - Iterates pages; terminates when resp == nil || resp.NextPage == 0
  - Filters forks if ignoreFork
  - getCloneURL(repo.CloneURL, repo.SSHURL) → SSH or HTTPS
  - Maps to canonical *Repository{CloneURL, Name, Namespace=owner.UserName, Private}
        │
        ▼
backUp (backup.go) — concurrent, bounded by MaxConcurrentClones=20
  - New repo: git clone
  - Existing repo: git pull  OR  git remote update --prune (bare)
  - HTTPS: injects gitHostUsername:gitHostToken into URL
```

### Integration Points

- Shares `backUp`, `setupBackupDir`, `getCloneURL`, and `MaxConcurrentClones` with all other providers.
- `gitHostToken` and `gitHostUsername` are package-level globals set before cloning; the ordering contract is implicit (set in `handleGitRepositoryClone`, then used in `backUp`).
- Uses `codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2 v2.2.0` — a Forgejo-native fork of the go-gitea/gitea-sdk.

---

## Implementation Details

### Phase 1: Core Functionality (COMPLETED)

- `newForgejoClient`: reads `FORGEJO_TOKEN`, constructs base URL from `knownServices["forgejo"]` or custom `--githost.url`, creates SDK client with `SetToken` + `SetForgejoVersion("")`.
- `getForgejoRepositories`: dispatches on `forgejoRepoType`; calls `paginateForgejoRepositories` with an appropriate SDK closure.
- `paginateForgejoRepositories`: generic paginator accepting a `func(page int) ([]*forgejo.Repository, *forgejo.Response, error)` closure — the most factored paginator in the codebase (other providers inline their loops).
- Config file: `forgejo:` YAML section with `repo_type`; validated via `handleValidateConfig`.

### Phase 2: Starred Repos (COMPLETED)

- `"starred"` repo type path: pre-flight `GetMyUserInfo()` to obtain numeric user ID, then `SearchRepos(StarredByUserID: id)` paginated.

### Phase 3: Potential Improvements (NOT STARTED)

See Future Enhancements section.

---

## Key Technical Decisions

### Decision 1: Extracted paginator closure
**Context:** `user` and `starred` listing use different SDK calls but identical pagination logic.
**Implementation:** `paginateForgejoRepositories` accepts a closure; callers construct the closure.
**Trade-offs:** Eliminates loop duplication. Other providers do not follow this pattern — a refactor opportunity exists.

### Decision 2: `SetForgejoVersion("")` disables version negotiation
**Context:** The Forgejo SDK uses the server version to pick API variants. Passing `""` disables this.
**Implementation:** `forgejo.NewClient(url, forgejo.SetToken(t), forgejo.SetForgejoVersion(""))`.
**Trade-offs:** Works against any Forgejo version without a pre-flight version check, but may silently use the wrong API variant against a very old or very new server.

### Decision 3: Manual URL construction for default host
**Context:** `knownServices["forgejo"]` stores `"codeberg.org"` (no scheme). The client prepends `"https://"`.
**Implementation:** `url := "https://" + knownServices["forgejo"]`
**Trade-offs:** Works correctly today. If the map value ever gains a scheme, this produces a malformed URL. Every other provider relies on SDK defaults or receives a `*url.URL`.

---

## Current State

### What's Working
- Token auth, client construction, owned-repo listing, starred-repo listing
- Paginated fetching with correct termination
- Fork filtering
- HTTPS and SSH clone URL selection
- Config file `forgejo:` section with `repo_type` default and validation
- CLI flag `--forgejo.repoType`
- Custom host via `--githost.url`
- `setupBackupDir` correctly derives directory from Forgejo host

### Known Issues

1. **`log.Fatalf` in starred branch** (`forgejo.go`): the `GetMyUserInfo()` error path calls `log.Fatalf` instead of returning an error, bypassing caller error handling. All other error paths in the function return `(nil, error)`.

2. **Double `GetMyUserInfo` call for starred repos**: `getUsername` (called before `getForgejoRepositories`) and the `"starred"` branch both call `GetMyUserInfo()` — two identical API round-trips.

3. **Hardcoded URL scheme** (`client.go:206`): `"https://" + knownServices["forgejo"]` — only Forgejo assembles its URL this way; no scheme-aware guard.

4. **`gitHostToken` set as side effect** inside `newForgejoClient` before client is returned — implicit ordering dependency with `backUp`.

5. **Token visible in HTTPS clone URLs** (`backup.go`): `username:token@host` format appears in `ps aux` and `git remote -v`.

### Technical Debt
- No organisation repository support (`client.ListOrgRepos` / `client.ListMyOrgs` exist in the SDK but are unused).
- `config_file_test.go` has no Forgejo-specific test cases (missing `FORGEJO_TOKEN` / invalid `repo_type`).
- `client_test.go` smoke test does not assert base URL or token correctness for Forgejo.
- `SetForgejoVersion("")` has no documentation comment explaining the choice.

---

## Future Enhancements

### High Priority
- [ ] Replace `log.Fatalf` in starred-repo `GetMyUserInfo` error path with `return nil, err`
- [ ] Cache `GetMyUserInfo` result to avoid the double call when `repoType == "starred"`

### Medium Priority
- [ ] Add Forgejo org repository support (`forgejo.repoType=org` or similar)
- [ ] Add `config_file_test.go` cases for `forgejo` service (missing token, invalid repo_type)
- [ ] Add `client_test.go` case asserting base URL and `gitHostToken` for `newForgejoClient`
- [ ] Document `SetForgejoVersion("")` rationale in a code comment

### Low Priority / Nice to Have
- [ ] Refactor URL construction to use `url.URL{Scheme: "https", Host: knownServices["forgejo"]}` instead of string concatenation
- [ ] Consider applying the `paginateForgejoRepositories` closure pattern to GitHub and GitLab paginators for consistency

---

## Testing

### Current Coverage
- `repositories_test.go:265–308`: two integration-style tests (require live `FORGEJO_TOKEN`)
- `backup_test.go:152–233`: `setupBackupDir` covers Forgejo host path derivation
- `client_test.go:50–55`: smoke test that `newClient("forgejo", ...)` returns `*forgejo.Client`

### Testing Gaps
- No unit tests for `getForgejoRepositories` `"user"` or `"starred"` branches (mock SDK needed)
- No `config_file_test.go` coverage for Forgejo validation paths
- No test asserting `gitHostToken` is set correctly after `newForgejoClient`

---

## Documentation

### Current Documentation
- `README.md`: mentions Forgejo and `FORGEJO_TOKEN`; describes `--forgejo.repoType` flag
- `gitbackup.yml.example`: includes `forgejo:` section

### Documentation Needs
- Clarify `SetForgejoVersion("")` behaviour in a code comment
- Note that org backup is not supported (unlike GitHub)

---

## Dependencies

### External Dependencies
- `codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2 v2.2.0` — Forgejo-native SDK

### Internal Dependencies
- `backup.go` — `backUp`, `setupBackupDir`, `getCloneURL`
- `git_repository_clone.go` — `handleGitRepositoryClone`, `MaxConcurrentClones`
- `repositories.go` — provider dispatch
- `helpers.go` — `getUsername`
- `options.go` — flag wiring
- `config_file.go` — YAML parsing and validation

---

## Notes

**Discovered Information:**
- `paginateForgejoRepositories` is the most cleanly abstracted paginator in the codebase; other providers duplicate the loop inline.
- The `knownServices` map stores bare hostnames (no scheme) for all providers. Only Forgejo's client construction manually prepends `"https://"`.
- The starred-repo path requires a numeric user ID (SDK limitation vs GitHub's string-based `Activity.ListStarred`), forcing a pre-flight `GetMyUserInfo()` call.

**Retrospective Assessment:**
- Core listing and pagination are correct and well-structured.
- The `log.Fatalf` in the starred error path is a reliability hazard.
- Org repo support is a natural next extension given the SDK already exposes the needed endpoints.

---

*This retrospective plan was created by analysing existing code. Use `/start-feature forgejo-repo-backup` to begin making improvements.*
