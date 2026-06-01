# OS Keyring Token Storage - Task Checklist

**Last Updated:** 2026-05-31
**Progress:** Complete (Existing Feature)

---

## Original Implementation (COMPLETED)

All original implementation tasks have been completed. This feature was documented retrospectively.

- [x] Core save/get keyring abstraction implemented (`saveToken`, `getToken`)
- [x] Three-tier priority chain: env var → keyring → OAuth flow
- [x] Integration into `newGitHubClient` / `newClient` construction path
- [x] Retrospective documentation created

---

## Future Enhancements

See `implementation.md` Phase 3 / Future Enhancements section for potential improvements. Key items:

- [ ] Fix silent error masking in `getToken` (High priority)
- [ ] Restrict `AllowedBackends` or warn on plaintext fallback (High priority)
- [ ] Replace `panic` in `startOAuthFlow` with proper error returns (High priority)
- [ ] Only call `saveToken` when token was obtained via OAuth (Medium)
- [ ] Add unit tests for keyring paths (Medium)
- [ ] Support GitHub Enterprise device-flow URLs (Medium)
- [ ] Extend keyring to GitLab / Bitbucket / Forgejo (Medium)

---

*This task file was created retrospectively. Add new tasks here when working on enhancements.*
