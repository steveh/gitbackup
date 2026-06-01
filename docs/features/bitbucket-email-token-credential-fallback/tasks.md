# Bitbucket Email/Token Credential Fallback - Task Checklist

**Last Updated:** 2026-05-31
**Progress:** Complete (Existing Feature)

---

## Original Implementation (COMPLETED)

- [x] Credential resolution logic in `newBitbucketClient` (`client.go:173–204`)
- [x] `gitHostToken` set for downstream HTTPS clone URL injection
- [x] Fatal errors on missing credentials
- [x] Retrospective documentation created

---

## Future Enhancements

See `implementation.md` Future Enhancements for full details.

### High Priority
- [ ] Fix `handleValidateConfig` (`config_file.go:215`) to also accept `BITBUCKET_EMAIL`
- [ ] Assign `bitbucketEmailOrUsername` to `gitHostUsername` (or verify HTTPS clone works without it)

### Medium Priority
- [ ] Add unit tests for each env var fallback path
- [ ] Return errors instead of `log.Fatal` for unit-testability

### Low Priority
- [ ] Deprecation notice when `BITBUCKET_PASSWORD` is used
- [ ] Document resolution order in README / `.env.example`

---

*This task file was created retrospectively. Add new tasks here when working on enhancements.*
