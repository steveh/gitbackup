# GitLab API URL Path Append - Implementation Plan (Retrospective)

**Status:** Implemented (Documented Retrospectively)
**Originally Implemented:** Unknown
**Documented:** 2026-05-31
**Last Updated:** 2026-05-31

---

## Executive Summary

`parseGitHostURL` (`client.go:92–109`) is a shared URL-parsing function called by `newClient` before constructing any service client. For GitLab, it appends `/api/v4/` to the parsed URL via `url.ResolveReference` so the GitLab client receives the correct API base URL. For all other services the parsed URL is returned unchanged. The function returns `nil` for empty input, and each downstream client constructor handles nil by keeping its SDK default.

**Note:** This is a retrospective implementation plan created by analyzing the existing codebase. The feature has already been implemented.

---

## Goals

### Primary Goals

- Parse a user-supplied custom git host URL into a `*url.URL` for use by service client constructors.
- For GitLab, ensure the base URL includes the required `/api/v4/` API path prefix.
- Return `nil` for empty input so callers retain their SDK defaults.

### Success Criteria

- [x] Empty `gitHostURL` returns `nil`
- [x] GitLab custom URL has `/api/v4/` appended
- [x] Non-GitLab URLs returned unchanged
- [x] `TestNewClient` covers GitLab custom URL with `/api/v4/` assertion
- [ ] GitLab URL with a sub-path and no trailing slash handled correctly (currently drops the sub-path)
- [ ] GitLab URL already containing `/api/v4/` does not produce `/api/v4/api/v4/`
- [ ] Malformed / no-scheme URLs are validated before use
- [ ] `--githost.url` usage string corrected to say "Full URL" not "DNS"

---

## Current Architecture

### Key Components

| File | Lines | Role |
|---|---|---|
| `client.go` | 92–109 | `parseGitHostURL` — URL parsing + GitLab path append |
| `client.go` | 75–90 | `newClient` — sole caller of `parseGitHostURL` |
| `client.go` | 122–124 | `newGitHubClient` — sets `client.BaseURL` from parsed URL |
| `client.go` | 161–163 | `newGitLabClient` — passes URL string to `gitlab.WithBaseURL` |
| `client.go` | 200–202 | `newBitbucketClient` — calls `client.SetApiBaseURL(*parsed)` |
| `client.go` | 213–215 | `newForgejoClient` — uses URL string as first arg |
| `options.go` | 24–28 | `--githost.url` flag definition (usage string misleading) |
| `client_test.go` | 14–63 | `TestNewClient` — covers GitLab custom URL happy path |

### Data Flow

```
gitHostURL (string flag / config value)
  → parseGitHostURL(gitHostURL, service)
      if empty → nil
      if gitlab → url.Parse → ResolveReference("api/v4/") → *url.URL
      else     → url.Parse → *url.URL
  → newXxxClient(parsedURL *url.URL)
      if nil → use SDK default base URL
      else   → apply parsed URL to SDK client
```

### Integration Points

- Called only from `newClient` (`client.go:76`), which is called from `main.go:45`.
- The returned `*url.URL` flows into all four service client constructors.
- `backup.go:111` also calls `url.Parse` on the same `gitHostURL` in `setupBackupDir` — separate parse, not shared.

---

## Implementation Details

### Phase 1: Core Functionality (COMPLETED)

```go
func parseGitHostURL(gitHostURL string, service string) *url.URL {
    if len(gitHostURL) == 0 {
        return nil
    }
    gitHostURLParsed, err := url.Parse(gitHostURL)
    if err != nil {
        log.Fatalf("Invalid git host URL: %s", gitHostURL)
    }
    if service == "gitlab" {
        api, _ := url.Parse("api/v4/")
        return gitHostURLParsed.ResolveReference(api)
    }
    return gitHostURLParsed
}
```

### Phase 2: Potential Improvements (NOT STARTED)

See Future Enhancements below.

---

## Key Technical Decisions

### Decision 1: `url.ResolveReference` for path append

**Context:** Appending `/api/v4/` to an arbitrary URL requires handling existing trailing slashes correctly. `ResolveReference` with a relative reference applies RFC 3986 path resolution.

**Implementation:** `gitHostURLParsed.ResolveReference(url.Parse("api/v4/"))`.

**Trade-offs:** Works for the common case (clean URL, no sub-path). Breaks for URLs with a sub-path and no trailing slash — the relative reference replaces the last path segment instead of appending. Also redundant: the go-gitlab SDK already appends `api/v4/` in `setBaseURL` if not present, so this code path can silently double-append.

### Decision 2: Service-specific branch in shared function

**Context:** Only GitLab requires an API path prefix; GitHub/Bitbucket/Forgejo SDKs accept the host URL directly.

**Implementation:** `if service == "gitlab"` guard inside `parseGitHostURL`.

**Trade-offs:** Single function handles all services. Adding a new service with a different API path suffix requires editing this function.

### Decision 3: `log.Fatalf` on URL parse error

**Context:** `url.Parse` almost never returns an error — Go's parser is highly permissive. Malformed URLs (bare hostnames, missing scheme) parse successfully with empty `Host`.

**Implementation:** `log.Fatalf` at `client.go:100`.

**Trade-offs:** Practically unreachable. Malformed URLs pass silently and produce wrong behaviour downstream (empty `gitHost` in backup directory path, wrong API base URL).

---

## Current State

### What's Working

- Clean GitLab custom URL (e.g. `https://gitlab.mycompany.com`) has `/api/v4/` appended correctly.
- Non-GitLab services receive the URL unchanged.
- `nil` return for empty input allows all four constructors to use SDK defaults.

### Known Issues

1. **GitLab URL with sub-path and no trailing slash** (`https://host/gitlab`): `ResolveReference("api/v4/")` drops the sub-path, producing `https://host/api/v4/` instead of `https://host/gitlab/api/v4/`. All API calls will fail with 404.
2. **GitLab URL already containing `/api/v4/`**: produces `…/api/v4/api/v4/` — double-append. Users following the go-gitlab SDK README example (`https://git.mydomain.com/api/v4`) will get broken URLs.
3. **The `/api/v4/` append is redundant**: the go-gitlab SDK's `setBaseURL` already appends `api/v4/` unless the path already ends with it. Removing the append from `parseGitHostURL` and passing the raw URL to `WithBaseURL` would be simpler and correct for all cases.
4. **Malformed URLs** (bare hostname, no scheme) parse without error and produce `Host: ""`, silently creating wrong API URLs and backup directories at `<dir>/`.
5. **`--githost.url` usage string** (`options.go:27`) says `"DNS of the custom Git host"` — should say `"Full URL of the custom Git host (e.g. https://gitlab.mycompany.com)"`.

### Technical Debt

- `parseGitHostURL` contains service-specific knowledge; new services with different API path requirements require editing it.
- `client.go:213`: `"https://" + knownServices["forgejo"]` is inconsistent with idiomatic URL construction.
- No validation that the parsed URL has a non-empty scheme and host.

---

## Future Enhancements

### High Priority

- [ ] Fix sub-path handling: ensure the base URL ends with `/` before `ResolveReference`, or remove the append entirely and let the go-gitlab SDK handle it
- [ ] Guard against malformed URLs (empty `Host` after `url.Parse`) in `parseGitHostURL` or `validateConfig`

### Medium Priority

- [ ] Remove the `/api/v4/` append from `parseGitHostURL` and delegate to the SDK — eliminates the double-append bug and the sub-path bug simultaneously
- [ ] Add `TestParseGitHostURL` table test: clean URL, sub-path without trailing slash, sub-path with trailing slash, URL already containing `/api/v4/`, bare hostname, no-scheme input
- [ ] Fix `--githost.url` usage string in `options.go:27`

### Low Priority / Nice to Have

- [ ] Replace `parseGitHostURL` service-specific branch with a `apiPathSuffix map[string]string` to make it extensible for future services
- [ ] Fix `client.go:213` Forgejo URL construction to use `url.URL{Scheme: "https", Host: …}.String()`

---

## Testing

### Current Coverage

`TestNewClient` (`client_test.go:14–63`):
- GitLab default (no custom URL): type assertion only
- GitLab custom URL `https://git.mycompany.com`: asserts `BaseURL()` equals `https://git.mycompany.com/api/v4/` — covers the happy path

### Testing Gaps

- GitLab URL with sub-path and no trailing slash (broken case)
- GitLab URL with sub-path and trailing slash (correct case, untested)
- GitLab URL already containing `/api/v4/` (double-append bug)
- Bare hostname input (`gitlab.mycompany.com` — no scheme)
- Bitbucket custom URL (no test exists for Bitbucket with a non-empty URL)
- Forgejo custom URL — type assertion only, URL not verified

---

## Documentation

### Current Documentation

No user-facing documentation for the URL format. The `--githost.url` flag usage string misleadingly says "DNS" rather than "full URL".

### Documentation Needs

- Flag usage string correction
- README note on expected URL format (include scheme, no need to add `/api/v4/`)

---

## Dependencies

### External Dependencies

- `net/url` (stdlib) — `url.Parse`, `url.ResolveReference`
- `github.com/xanzy/go-gitlab` — `gitlab.WithBaseURL`, SDK's internal `setBaseURL`
- `log` (stdlib) — fatal on parse error

### Internal Dependencies

- `client.go:75–90` (`newClient`) — sole caller
- `options.go:24–28` — flag definition that feeds `gitHostURL`
- `backup.go:104–134` (`setupBackupDir`) — independent second parse of the same `gitHostURL`

---

## Notes

**Discovered Information:**
- The go-gitlab SDK already appends `api/v4/` internally. The code in `parseGitHostURL` is therefore redundant. It works by coincidence for the common case (the SDK sees the suffix already present and skips its own append), but causes a double-append bug if the user supplies a URL already containing `/api/v4/`.
- `url.ResolveReference` with a relative (no leading slash) reference replaces the last path segment of the base URL. A base URL with no trailing slash and a sub-path (e.g. `/gitlab`) has the sub-path segment replaced, not appended to.
- `url.Parse` accepts almost any string without an error; the `log.Fatalf` parse-error path is practically unreachable.

**Retrospective Assessment:**
- The function is correct for the common case but fragile for sub-path installations and double-append scenarios.
- The simplest fix — remove the GitLab-specific append and rely on the SDK — would eliminate both active bugs.

---

*This retrospective plan was created by analyzing existing code. Use `/start-feature gitlab-api-url-path-append` to begin making improvements.*
