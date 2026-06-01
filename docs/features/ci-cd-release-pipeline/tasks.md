# ci-cd-release-pipeline — Tasks

## Fix Go version mismatch in release workflow

File: `.github/workflows/goreleaser.yml:25`

Change `go-version: 1.24` to `go-version: '1.25'` to match `go.mod` and all other workflows.

## Upgrade CodeQL action to v3

File: `.github/workflows/codeql-analysis.yml:42,53,66`

Replace all three `github/codeql-action/*@v1` references with `@v3`. GitHub Actions v1 is deprecated and no longer receives updates.

## Add github-actions ecosystem to Dependabot

File: `.github/dependabot.yml`

Add:
```yaml
- package-ecosystem: "github-actions"
  directory: "/"
  schedule:
    interval: "weekly"
```

This ensures future action version drift is caught automatically.

## Add Docker layer caching to docker-publish.yml

File: `.github/workflows/docker-publish.yml`

Add `cache-from` and `cache-to` to the `docker/build-push-action@v6` step:
```yaml
cache-from: type=gha
cache-to: type=gha,mode=max
```

## Add Go module cache to backup.yml

File: `.github/workflows/backup.yml`

Add a cache step before `go build`, or add `cache: true` to the `actions/setup-go` step if used, to avoid downloading all dependencies on every scheduled run.

## Extract hardcoded values in backup.yml to variables or secrets

Files: `.github/workflows/backup.yml:34,36`

Move `ap-southeast-2` and `gitbackup-echorand` to repository variables so the workflow is not tied to project-owner-specific infrastructure.
