# Known Services Default Hostname Registry - Task Checklist

**Last Updated:** 2026-05-31
**Progress:** Complete (Existing Feature)

---

## Original Implementation (COMPLETED)

All original implementation tasks have been completed. This feature was documented retrospectively.

- [x] `knownServices` map defined in `main.go:23–28`
- [x] `validateConfig` uses map for service name gating
- [x] `handleValidateConfig` uses map for validate subcommand
- [x] `setupBackupDir` uses map for default hostname derivation
- [x] `newForgejoClient` uses map for default base URL
- [x] Retrospective documentation created

---

## Future Enhancements

See `implementation.md` Phase 3 / Future Enhancements section for potential improvements.

Key items:
- Move `validateConfig` before `setupBackupDir` to prevent phantom directory creation
- Generate error messages dynamically from map keys
- Replace string concatenation in `newForgejoClient` with `url.URL` construction
- Add a cross-check test that `knownServices`, `newClient`, and `getRepositories` stay in sync

---

*This task file was created retrospectively. Add new tasks here when working on enhancements.*
