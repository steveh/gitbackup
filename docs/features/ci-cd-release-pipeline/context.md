# ci-cd-release-pipeline — Context

## Purpose

The pipeline handles four distinct concerns: continuous testing across all target platforms, cross-platform binary release via goreleaser, Docker image publishing to GHCR, and an operational self-backup workflow.

## Bugs and Issues

### 1. Go version mismatch in release workflow (`.github/workflows/goreleaser.yml:25`)

`goreleaser.yml` uses `go-version: 1.24`. All other files — `ci.yml`, `Dockerfile`, `go.mod` — use `1.25`. Release binaries are built with a different toolchain than what tests run against.

### 2. CodeQL action version is deprecated (`.github/workflows/codeql-analysis.yml:42,53,66`)

All three CodeQL steps reference `github/codeql-action@v1`. GitHub deprecated v1 and v2; current version is v3. Outdated action versions may silently fail or stop receiving updates.

### 3. No Docker layer caching (`.github/workflows/docker-publish.yml`)

`docker/build-push-action@v6` is invoked without `cache-from`/`cache-to`. Every release build fetches all layers from scratch.

### 4. Dependabot does not update workflow action versions (`.github/dependabot.yml`)

Only the `gomod` ecosystem is configured. The `github-actions` ecosystem is absent, so action pinned versions (e.g. the outdated `codeql-action@v1`) will not receive automated PRs.

### 5. Hardcoded region and bucket in backup workflow (`.github/workflows/backup.yml:34,36`)

`AWS_DEFAULT_REGION: ap-southeast-2` and bucket `gitbackup-echorand` are hardcoded in the workflow file. These are project-owner-specific values committed into a public repository, which is informational but not a secret leak (no credentials are hardcoded).

### 6. `go build` in backup.yml has no module cache (`.github/workflows/backup.yml`)

The backup workflow runs `go build` without a prior cache step. Every scheduled run downloads all dependencies from scratch.

### 7. No `goarch` specified in goreleaser builds

`.goreleaser.yml` specifies `goos` but not `goarch`. Goreleaser defaults to `amd64`, `arm64`, `386`; the archive template handles `amd64`→`x86_64` and `386`→`i386` renames but `arm64` is left as-is. This is correct behaviour but it means the set of architectures produced is implicit.

## Relationship to application code

The `backup.yml` workflow uses `-github.createUserMigration` mode, which exercises `handleGithubCreateUserMigration` and `getGithubUserOwnedOrgs`. It does not test the clone/backup path. The workflow documents the intended production usage pattern for the project owner.

The goreleaser config produces archives containing `LICENSE` and `README.md` alongside the binary.
