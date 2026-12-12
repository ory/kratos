# Releases

## Version tags

`v<upstream version>-luzilla.<n>`, for example `v26.2.0-luzilla.3`.

- The upstream part shows which Ory release we sit on.
- `<n>` starts at 1 after each upstream update and counts up.
- The tag never collides with an Ory tag.

Semver reads this as a pre-release. The goreleaser config sets
`prerelease: false` so GitHub shows it as a normal release.

The release workflow only reacts to `v*-luzilla.*` tags. Ory's tags, pushed
during an upstream update, do not trigger it.

## When to release

- A dependency bump fixes a vulnerability that `govulncheck` reports as
  reachable.
- A new Go patch release fixes a vulnerability in the standard library.
- A base image update fixes a vulnerability the image scan reports.
- Otherwise: once a month, if anything was merged.

## How

1. CI on `luzilla` is green.
2. Tag and push:

   ```sh
   git switch luzilla && git pull
   git tag v26.2.0-luzilla.1
   git push origin v26.2.0-luzilla.1
   ```

3. `luzilla-release.yml` runs goreleaser. It builds linux/amd64 and
   linux/arm64 and pushes `ghcr.io/luzilla/ory-kratos:<tag>`.
4. Check the GitHub release and pull the image once.

## Build

Config: `.goreleaser.luzilla.yml`.

The binary is static (`CGO_ENABLED=0`) and has no SQLite support.

## What we do not ship

Ory's release also does Homebrew, Docker Hub, docs, SDK publishing and a
newsletter. We do none of that.
