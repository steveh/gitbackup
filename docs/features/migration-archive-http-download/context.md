# Migration Archive HTTP Download - Context & Decisions

**Last Updated:** 2026-05-31
**Current Phase:** Retrospective Documentation
**Status:** Documented (Existing Feature)

---

## Quick Status

**What's Done:**
- Feature fully implemented (existing code)
- Retrospective documentation created

**What's Next:**
- Review for potential improvements (see implementation.md)

**Blockers:**
- None

---

## Key Files

- `user_data.go:163–180` — `downloadMigrationArchive` (core function)
- `user_data.go:32–38` — `getLocalMigrationFilepath`, `getLocalOrgMigrationFilepath`
- `user_data.go:112–117` — user migration download caller
- `user_data.go:144–150` — org migration download caller
- `user_migration_test.go:167–211` — user path integration tests
- `user_org_migration_test.go:226–270` — org path integration tests

---

## Important Decisions

**`http.DefaultClient`:** Used directly via `http.Get`. No custom client, no timeout. Works for the happy path (GitHub redirects to S3, default client follows redirects).

**No HTTP status check:** `http.Get` only errors on transport failures. A 403/500 from S3 returns `resp` with a non-200 status and `err=nil`. The function never inspects `resp.StatusCode`, so error response bodies are written to disk as if they were valid archives.

**`path` vs `filepath`:** Both filename helpers use `path.Join` (URL paths) instead of `filepath.Join` (OS paths). Coincidentally correct on Unix.

---

## Gotchas & Learnings

- **Silent corrupt archive:** A non-200 HTTP response (expired pre-signed URL, S3 error) produces a `.tar.gz` file containing HTML/JSON and returns `nil`. The caller treats it as a successful download.
- **No context propagation:** The caller's `ctx` is not forwarded. A process-level cancellation or deadline will not abort an in-progress download.
- **Partial file on failure:** `os.Create` opens the file before copy begins. A mid-stream failure leaves a partial `.tar.gz` on disk with no cleanup.
- **`defer out.Close()` silently drops write errors** that surface only during the OS buffer flush at close time (e.g. disk-full scenario).

---

*This context file was created retrospectively by analyzing existing code.*
