# Migration Archive HTTP Download - Implementation Plan (Retrospective)

**Status:** Implemented (Documented Retrospectively)
**Originally Implemented:** Unknown
**Documented:** 2026-05-31
**Last Updated:** 2026-05-31

---

## Executive Summary

`downloadMigrationArchive` (`user_data.go:163–180`) streams a GitHub migration archive from a pre-signed URL to a local `.tar.gz` file using `http.DefaultClient.Get` + `io.Copy`. It is called by both the user migration download path (`user_data.go:117`) and the org migration download path (`user_data.go:150`) after the polling state machine transitions to `migrationStateExported`.

The function is functionally minimal: no HTTP status check (a 403 or 500 silently writes an error body to disk), no timeout, no context propagation, no retry, no partial-file cleanup, and no progress reporting.

**Note:** This is a retrospective implementation plan created by analyzing the existing codebase. The feature has already been implemented.

---

## Goals

### Primary Goals
- Download a GitHub migration archive tar.gz from a pre-signed URL to the backup directory
- Support both user migration archives and org migration archives via a shared download function

### Success Criteria
- [x] Archive is streamed from URL to local file via `http.Get` + `io.Copy`
- [x] User migration filename: `<backupDir>/user-migration-<id>.tar.gz`
- [x] Org migration filename: `<backupDir>/<org>-migration-<id>.tar.gz`
- [x] Integration tests verify file exists after download
- [ ] Non-200 HTTP responses are detected and treated as errors
- [ ] Partial files are cleaned up on failure
- [ ] Context from caller is propagated to the HTTP request
- [ ] Download timeout is set
- [ ] `out.Close()` error is captured

---

## Current Architecture

### Key Components

| File | Lines | Role |
|---|---|---|
| `user_data.go` | 163–180 | `downloadMigrationArchive` — core HTTP GET + file write |
| `user_data.go` | 32–34 | `getLocalMigrationFilepath` — user archive path: `<backupDir>/user-migration-<id>.tar.gz` |
| `user_data.go` | 36–38 | `getLocalOrgMigrationFilepath` — org archive path: `<backupDir>/<org>-migration-<id>.tar.gz` |
| `user_data.go` | 112–117 | `downloadGithubUserMigrationData` caller — resolves URL via `UserMigrationArchiveURL` |
| `user_data.go` | 144–150 | `downloadGithubOrgMigrationData` caller — resolves URL via `MigrationArchiveURL` |
| `user_migration_test.go` | 167–211 | Integration tests for user download path |
| `user_org_migration_test.go` | 226–270 | Integration tests for org download path |

### Data Flow

```
downloadGithubUserMigrationData(ctx, client, migration, backupDir)
  → client.Migrations.UserMigrationArchiveURL(ctx, migrationID)  // pre-signed URL
  → getLocalMigrationFilepath(backupDir, migrationID)             // destination path
  → downloadMigrationArchive(archiveURL, archiveFilepath)

downloadGithubOrgMigrationData(ctx, client, org, migration, backupDir)
  → client.Migrations.MigrationArchiveURL(ctx, org, migrationID) // pre-signed URL
  → getLocalOrgMigrationFilepath(backupDir, org, migrationID)    // destination path
  → downloadMigrationArchive(archiveURL, archiveFilepath)
```

`downloadMigrationArchive` itself:
```
http.Get(archiveURL)             // http.DefaultClient, no timeout, no context
os.Create(archiveFilepath)       // creates or truncates, mode 0644 after umask
io.Copy(out, resp.Body)          // 32 KB internal buffer, streams to disk
```

### Integration Points

- Callers live inside the polling state machine in `downloadGithubUserMigrationData` / `downloadGithubOrgMigrationData`; download is only attempted after `migrationStateExported` is reached
- `backupDir` is the same backup directory used by the clone path, set in `appConfig`
- The `ctx` passed to the callers is not forwarded into `downloadMigrationArchive`

---

## Implementation Details

### Phase 1: Core Functionality (COMPLETED)

```go
func downloadMigrationArchive(archiveURL, archiveFilepath string) error {
    log.Printf("Downloading file to: %s\n", archiveFilepath)
    resp, err := http.Get(archiveURL)
    if err != nil {
        return fmt.Errorf("error downloading archive:%v", err)
    }
    defer resp.Body.Close()
    out, err := os.Create(archiveFilepath)
    if err != nil {
        return err
    }
    defer out.Close()
    _, err = io.Copy(out, resp.Body)
    return err
}
```

**Filename helpers:**
```go
func getLocalMigrationFilepath(backupDir string, migrationID int64) string {
    return path.Join(backupDir, fmt.Sprintf("user-migration-%d.tar.gz", migrationID))
}
func getLocalOrgMigrationFilepath(backupDir string, org string, migrationID int64) string {
    return path.Join(backupDir, fmt.Sprintf("%s-migration-%d.tar.gz", org, migrationID))
}
```

Both use `path.Join` (URL path package) rather than `filepath.Join` (OS path package).

---

## Key Technical Decisions

### Decision 1: `http.DefaultClient` with No Configuration
**Context:** Simple one-shot download function.
**Implementation:** `http.Get` uses the package-level default client.
**Trade-offs:** Zero configuration required; no timeout, no context support, no custom transport.

### Decision 2: No HTTP Status Check
**Context:** `http.Get` only returns an error for transport failures, not HTTP-level errors.
**Implementation:** `resp.StatusCode` is never checked.
**Trade-offs:** A 403 (expired pre-signed URL), 404, or 500 from S3 silently writes the HTML/JSON error body into the `.tar.gz` file and returns `nil`. The caller treats it as success.

### Decision 3: `path.Join` for OS File Paths
**Context:** `path` package was used instead of `filepath`.
**Implementation:** `path.Join(backupDir, filename)` in both filepath helper functions.
**Trade-offs:** Works on macOS/Linux (same separator); incorrect on Windows.

---

## Current State

### What's Working
- Archives are downloaded successfully under normal network conditions
- Both user and org paths share a single download function
- Redirect handling works correctly (`http.DefaultClient` follows up to 10 redirects; GitHub API returns 302/307 to the actual S3 URL)

### Known Issues
1. **Non-200 responses not detected.** A 403 (expired URL), 404, 500, or S3 error response body is written to the `.tar.gz` file and `nil` is returned. The archive is silently corrupt.
2. **No timeout.** A stalled S3 download hangs the process indefinitely.
3. **Context not propagated.** The caller's `ctx` is not used; cancellation and deadlines have no effect on the download.
4. **Partial files not cleaned up.** A mid-stream failure leaves a partial `.tar.gz` on disk.
5. **`out.Close()` error discarded.** A deferred close silently drops write errors that surface at flush time (e.g. disk full).
6. **`path` instead of `filepath`.** Cross-platform correctness issue.
7. **Error string missing space.** `"error downloading archive:%v"` should be `"error downloading archive: %v"`.

### Technical Debt
- `ioutil.ReadAll` used in related functions (`createGithubUserMigration:72`, `createGithubOrgMigration:90`, `DeleteGithubUserMigration:238`) — deprecated since Go 1.16, should be `io.ReadAll`
- No retry logic
- No progress reporting for large archives
- Org name not sanitised in `getLocalOrgMigrationFilepath`

---

## Future Enhancements

### High Priority
- [ ] Check `resp.StatusCode != http.StatusOK` and return an error — prevents corrupt archives on HTTP-level failures
- [ ] Delete partial file on `io.Copy` failure: use named return + conditional `os.Remove` in defer
- [ ] Capture `out.Close()` error (replace `defer out.Close()` with explicit close at end)
- [ ] Add `ctx context.Context` parameter; construct request with `http.NewRequestWithContext` and `http.DefaultClient.Do`

### Medium Priority
- [ ] Add download timeout via `context.WithTimeout` or a custom `http.Client`
- [ ] Replace `path.Join` with `filepath.Join` in `getLocalMigrationFilepath` and `getLocalOrgMigrationFilepath`
- [ ] Replace `ioutil.ReadAll` with `io.ReadAll` in `createGithubUserMigration`, `createGithubOrgMigration`, `DeleteGithubUserMigration`
- [ ] Skip re-download if file already exists and is non-empty (idempotent re-runs)

### Low Priority / Nice to Have
- [ ] Add retry with exponential backoff for transport errors and 5xx responses
- [ ] Log progress for large downloads (wrap `resp.Body` with a counting reader)
- [ ] Fix error string: `"error downloading archive:%v"` → `"error downloading archive: %v"`
- [ ] Sanitise org name in `getLocalOrgMigrationFilepath`

---

## Testing

### Current Coverage
- `user_migration_test.go`: transport error path (`TestDownloadGithubUserMigrationDataArchiveDownloadFail`), success path (`TestDownloadGithubUserMigrationDataArchiveDownload` — file existence only, content not verified)
- `user_org_migration_test.go`: mirrors user tests for org path

### Testing Gaps
- No test for non-200 HTTP status (403, 500) from archive server
- No test verifying file content matches what was served
- No test for partial download / mid-stream failure
- No test for `os.Create` failure (permissions)
- `downloadMigrationArchive` has no direct unit tests; only reachable via polling state machine in existing tests
- Test archive handler sets `r.Header.Set` on request instead of `w.Header().Set` on response (no functional impact, but is a test bug)

---

## Documentation

### Current Documentation
- No developer documentation for this function

### Documentation Needs
- Inline comments on `downloadMigrationArchive` describing the HTTP status gap and partial-file risk

---

## Dependencies

### External Dependencies
- `net/http` (standard library) — `http.DefaultClient`, `http.Get`
- `io` (standard library) — `io.Copy`
- `os` (standard library) — `os.Create`

### Internal Dependencies
- `getLocalMigrationFilepath` / `getLocalOrgMigrationFilepath` — filename construction
- `downloadGithubUserMigrationData` / `downloadGithubOrgMigrationData` — callers (state machine context)
- `backupDir` from `appConfig` — destination directory

---

## Notes

**Discovered Information:**
- GitHub's migration API returns a 302/307 redirect to the actual S3 pre-signed URL; `http.DefaultClient` follows this automatically, which is why the current implementation works despite looking like a direct URL download
- The test at `user_migration_test.go:174` sets `r.Header.Set("Content-Type", ...)` on the request object inside the handler — this is a no-op bug in the test (should be `w.Header().Set(...)`)

**Retrospective Assessment:**
- The HTTP status check absence is the highest-priority bug: corrupt archives with a nil error return will confuse users and are hard to diagnose
- The no-timeout issue is a reliability risk for long-running backup jobs in CI

---

*This retrospective plan was created by analyzing existing code. Use `/start-feature migration-archive-http-download` to begin making improvements.*
