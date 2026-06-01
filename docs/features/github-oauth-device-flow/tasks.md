# GitHub OAuth Device Flow - Task Checklist

**Last Updated:** 2026-05-31
**Progress:** Complete (Existing Feature)

---

## Original Implementation (COMPLETED)

All original implementation tasks have been completed. This feature was documented retrospectively.

- [x] Core device flow implemented (`startOAuthFlow`, `saveToken`, `getToken`, `getOrCreateGitHubToken`)
- [x] Integration with `newGitHubClient`
- [x] Retrospective documentation created

---

## Future Enhancements

See `implementation.md` Phase 3 / Future Enhancements section.

High priority:
- [ ] Fix `startOAuthFlow` to return `(string, error)` instead of panicking (`client.go:32`, `40`)
- [ ] Fix unconditional `saveToken` call — only save when token is freshly obtained from device flow (`client.go:144`)
- [ ] Add test coverage for OAuth/keyring path (interfaces/mocks for `device` and `keyring`)

Medium priority:
- [ ] Distinguish "item not found" from "keyring unavailable" in `getToken` error handling
- [ ] Add `--no-keyring` flag for headless/CI use
- [ ] Add user-facing message for expired stored token (401 response detection)

Low priority:
- [ ] Add comment explaining hardcoded client ID is intentionally public (`client.go:23`)
- [ ] Allow scope narrowing — omit `admin:org` when org migration is not being used
- [ ] Add `gitbackup token clear` subcommand to remove keyring entry

---

*This task file was created retrospectively. Add new tasks here when working on enhancements.*
