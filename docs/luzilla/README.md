# Luzilla fork of Ory Kratos

Ory drops code about twice a year. This fork fills the gap: dependency
updates, tests, releases. No feature work.

- [Upstream update](upstream-update.md): what to do when Ory drops code
- [Releases](release.md): how to cut a release
- [CI](ci.md): workflows, Dependabot, e2e tests

## Branches

| Branch    | Purpose                                             |
| --------- | --------------------------------------------------- |
| `master`  | Mirror of `ory/kratos`. Fast-forward only.          |
| `luzilla` | `master` plus our commits. Default branch on GitHub. |

`luzilla` must be the default branch. Dependabot reads its config only from
the default branch. Scheduled workflows only run from there.

## Commit rules

Two kinds of commits live on `luzilla`:

1. **Infra commits.** Workflows, Dependabot config, goreleaser config, these
   docs. The subject starts with `luzilla:`. They survive an upstream update.
2. **Dependency bumps.** Dependabot merges. They are thrown away on an
   upstream update and redone by Dependabot.

Rules for infra commits:

- Add new files. Do not edit Ory's files. Our files are named `luzilla-*` or
  live in `docs/luzilla/`.
- Delete Ory's workflow files in one commit of its own.
- Keep the number of commits small. Squash follow-up fixes into the commit
  they belong to before an upstream update.

## Ory's workflows

They need Ory's secrets and do things we do not want (newsletter, labels,
stale bot, release to Docker Hub). They are disabled in two ways:

1. **Deleted on `luzilla`.** This stops scheduled runs and pull request runs.
2. **Disabled in the repo settings.** A push to `master` runs the workflow
   files found on `master`, so deleting them on `luzilla` is not enough.

```sh
for wf in ci.yaml closed_references.yml codeql-analysis.yml \
  conventional_commits.yml cve-scan.yaml format.yml labels.yml \
  milestone.yml pm.yml stale.yml; do
  gh workflow disable "$wf" --repo Luzilla/ory-kratos
done
```

Check with `gh workflow list --all --repo Luzilla/ory-kratos`. Repeat after each
upstream update, Ory may have added workflows.

## Decisions

| Topic         | Decision                                         |
| ------------- | ------------------------------------------------ |
| Database      | PostgreSQL only                                  |
| Images        | `ghcr.io/luzilla/ory-kratos`                         |
| Platforms     | linux/amd64, linux/arm64                         |
| Version tags  | `v<upstream>-luzilla.<n>`, e.g. `v26.2.0-luzilla.1` |
| e2e tests     | Playwright on PostgreSQL first, see [CI](ci.md)  |
