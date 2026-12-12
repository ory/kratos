# Upstream update

Run this when Ory drops new code.

The idea: do not rebase the whole branch. Start fresh from the new `master`
and bring over only the infra commits. Dependency bumps would conflict in
every `go.mod` and `go.sum`, so Dependabot redoes them.

## 1. Update master

```sh
git fetch upstream --tags
git switch master
git merge --ff-only upstream/master
git push origin master --tags
```

If `--ff-only` fails, someone committed to `master`. Fix that first.

## 2. Disable new Ory workflows

```sh
gh workflow list --all --repo Luzilla/ory-kratos
gh workflow disable <file> --repo Luzilla/ory-kratos
```

## 3. Build the new branch

List the infra commits, oldest first:

```sh
git log --reverse --format='%h %s' --grep='^luzilla:' master..origin/luzilla
```

Pick them onto the new `master`:

```sh
git switch -c luzilla-next master
git cherry-pick $(git log --reverse --format=%h --grep='^luzilla:' master..origin/luzilla)
```

Expected conflicts:

- Ory changed a workflow file we deleted: keep it deleted (`git rm <file>`).
- Ory added a workflow file: delete it in the "remove Ory workflows" commit.

## 4. Check what changed upstream

Our files copy bits from Ory's files. Compare and update ours:

| Ory file                   | Our file                  | Look for                         |
| -------------------------- | ------------------------- | -------------------------------- |
| `.github/workflows/ci.yaml` | `luzilla-ci.yml`         | Go/Node setup, services, e2e steps |
| `.goreleaser.yml`          | `.goreleaser.luzilla.yml` | ldflags, build tags              |
| `.docker/Dockerfile-*`     | same files, Dependabot    | base images                      |
| `go.mod` files             | `.github/dependabot.yml`  | new or removed modules           |

Use `git diff <old-master>..master -- <file>` on `master` to see the change.

## 5. Test

```sh
git push origin luzilla-next
```

CI runs on `luzilla-next`. Wait for green.

## 6. Replace luzilla

This overwrites the remote `luzilla` branch. Old releases stay reachable
through their tags.

```sh
git push --force-with-lease origin luzilla-next:luzilla
git push origin --delete luzilla-next
git switch luzilla && git reset --hard origin/luzilla
```

Dependabot closes or rebases its open pull requests by itself. Start a run by
hand in the repo under Insights, Dependency graph, Dependabot.

## 7. Release

Once the first round of bumps is merged, cut `v<new upstream>-luzilla.1`.
See [Releases](release.md).
