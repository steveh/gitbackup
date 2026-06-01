# GitLab API URL Path Append - Task Checklist

**Last Updated:** 2026-05-31
**Progress:** Complete (Existing Feature)

---

## Original Implementation (COMPLETED)

- [x] `parseGitHostURL` parses and returns nil for empty input
- [x] GitLab-specific `/api/v4/` append via `url.ResolveReference`
- [x] All four service constructors guard against nil parsed URL
- [x] `TestNewClient` covers GitLab happy-path URL assertion
- [x] Retrospective documentation created

---

## Future Enhancements

See `implementation.md` Future Enhancements for full details.

### High Priority
- [ ] Fix sub-path handling: ensure base URL ends with `/` before `ResolveReference` (or remove the append and let the go-gitlab SDK handle it)
- [ ] Guard against malformed URLs with empty `Host` in `parseGitHostURL` or `validateConfig`

### Medium Priority
- [ ] Remove `/api/v4/` append from `parseGitHostURL`; let SDK append it (eliminates double-append bug and sub-path bug)
- [ ] Add `TestParseGitHostURL` table test covering all edge cases
- [ ] Fix `--githost.url` usage string in `options.go:27`

### Low Priority
- [ ] Replace service-specific branch with `apiPathSuffix map[string]string`
- [ ] Fix Forgejo URL construction in `client.go:213` to use idiomatic `url.URL{…}`

---

*This task file was created retrospectively. Add new tasks here when working on enhancements.*
