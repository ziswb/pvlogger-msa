# Continuous update workflow — pvlogger-msa

How dependency updates get from an upstream release into a running
PVLogger: what runs by itself, what the operator (the repository owner)
does, and why. Same structure in all three repositories of the homelab
(`docs/continuous-update-workflow.md` in infrastructure and
homelab-platform). Decisions behind it: ADR-0024 (the chart lives here),
ADR-0027 (the chart tag publishes), ADR-0028 (Renovate). The technical
checklist for an upgrade (where versions live, the behaviour checks, pitfalls)
is [UPGRADING.md](UPGRADING.md).

## 1. The three repositories at a glance

```
pvlogger-msa      ── tag chart/vX.Y.Z ──┐
                                        ├─> infrastructure: Renovate PR for the pin ─> deployed
homelab-platform  ── signed tag vX.Y.Z ─┘
```

Both public repositories release; only **infrastructure** (the private
deployment repository of the reference site) deploys. A merge here changes
nothing in production until a chart release arrives there as a Renovate PR.

| | infrastructure | pvlogger-msa (this repo) | homelab-platform |
|---|---|---|---|
| Hosted on | Forgejo on the central host (private) | GitHub (public) | GitHub (public) |
| Renovate | self-hosted on the central host, hourly | Mend app, Saturdays 00–06 Zurich time | Mend app, no schedule |
| Dependabot | — | GitHub Actions pins | Actions, CI tools, test images |
| Who merges | the deployer (auto tier) or the operator | the operator | the operator |
| A merge on `main` … | is deployed (auto, approve) or deployed by the operator (manual) | changes nothing in production | changes nothing in production |
| Release | none: `main` is what runs | tag `chart/vX.Y.Z`: images + chart on GHCR | signed tag `vX.Y.Z`: GitHub Release |
| Reaches production via | itself | a PR in infrastructure for its chart pin | a PR in infrastructure for its pin in `ansible/requirements.yml` |

Why a release step at all: a chart version names a set of image versions
that were tested together, and released versions are never overwritten, so
the previous chart is always a working rollback target.

## 2. Who does what

Automatic steps are marked **[auto]**, the operator's **[you]**.

1. **[auto] Renovate** (`renovate.json5`) runs Saturdays 00–06 Zurich
   time and opens at most one PR per group, for patch and minor: *JVM libraries*, *Go
   modules*, *Frontend (npm)*, *Base images* (every `FROM`, tag and digest),
   *Chart images* (the third-party images in `values.yaml`), and *Lock file
   maintenance* (the frontend's `package-lock.json` regenerated within the
   allowed ranges, which moves the transitive npm dependencies the groups
   leave alone). One PR per ecosystem keeps `git bisect` and reverts cheap. Majors, the Go toolchain
   beyond a patch and Gradle itself wait on the Dashboard (section 3).
   Security fixes (title ends in `[SECURITY]`) do not wait for Saturday.
2. **[auto] Dependabot** (`.github/dependabot.yml`) opens one weekly PR for
   the GitHub Actions pins, Saturdays.
3. **[auto] CI** runs on every PR and ends in the check `ci-ok`.
4. **[you] Review and merge** (section 4).
5. **[you] Release**: one bump commit and a tag (section 5).
6. **[auto] `release.yml`** builds the changed images for amd64 and arm64
   and publishes them and the chart to GHCR.
7. **[auto] infrastructure's Renovate** opens a PR for the chart pin within
   the hour; **[you]** merge it there after its dry run is green; **[auto]**
   its deployer deploys it. **[you]** watch the first CronJob runs.
8. **[you] What Renovate does not cover** (section 6).

## 3. The Dependency Dashboard

The issue *Dependency Dashboard*, rewritten by Renovate on every run.

| Section | Means | What to do |
|---|---|---|
| Pending Approval | A major, the Go toolchain beyond a patch, or Gradle: no PR until approved. | Decide first (section 4, *Majors*), then tick the box: the PR follows on the next run. Unticked = stay on the old version. |
| Awaiting Schedule | Seen between two Saturdays. | Nothing; it comes next Saturday. Tick to get the PR now. |
| Open | A PR exists. "Open" means only *not merged yet*. | Section 4. |
| Rate-Limited, Errored | Renovate's own limits, or a failed lookup. | Tick to retry; a lookup that keeps failing is a config issue. If *all* groups are errored, look for a 429 under *Repository Problems*: one rate-limited host stops the whole run. Maven libraries are therefore looked up on Google's Maven Central mirror (`renovate.json5`). |
| Detected Dependencies | Every pin it found; `→ [Updates: …]` also lists versions held back on purpose (the Postgres client's major, TypeScript beyond Angular's range: comments in `renovate.json5`). | Nothing. |

## 4. Pull requests: states and what to do

**What the PR shows:** the check `ci-ok` (green, red, or running), the
group in the title, Renovate's release notes in the body.

- **Renovate, patch/minor group:** wait for `ci-ok`. For a group that
  changes runtime behaviour (JVM libraries, Go modules, Frontend, Lock file
  maintenance) also the
  before/after capture (UPGRADING.md, *Procedure* step 6); base and chart
  images need CI only. Then *Squash and merge* (the only method allowed),
  title kept. A Chart images PR leaves `Chart.yaml`'s version alone: CI
  warns that the next release must raise it, and the release's bump commit
  does (section 5).
- **Red CI:** fix it on the PR branch, or close the PR.
- **Dependabot (Actions):** `ci-ok` green, *Squash and merge*. Changes no
  image, needs no release.
- **Majors** (and toolchain changes) need approval first: a table with one
  row per bump (from → to, pros, cons and breaking changes, risk, effort);
  the operator picks. Then tick it on the Dashboard and do the work on the
  PR branch as in UPGRADING.md (one major at a time, Angular with
  `ng update`).
- **Close** a PR to skip a version: Renovate does not reopen it.
- **Autoclosed**: the version is already on `main` or a rule excludes it.

## 5. Releasing

**When a release is needed:** whenever something that ends up in an image
or the chart changed since the last `chart/v*` tag, and it should reach
production. Several weeks of merges can wait for one release; a security
fix should not.

| Changed since the last tag | Image bump | Chart bump |
|---|---|---|
| Code, dependencies or base image of a module | patch (minor for a runtime or framework major) of that module's `LABEL version` | the highest bump among its changes: an image patch is a chart patch, an image minor a minor |
| Chart templates or third-party chart images | — | patch; minor for a new values key; major for a removed or renamed key or a changed default existing installs notice (chart README) |
| CI, Actions, docs, tests only | — | none: no release needed |

**Steps:**

1. **[you] Bump commit** on `main` (UPGRADING.md, *Procedure* step 7): the
   new `LABEL version` in each changed module's Dockerfile, the same tag in
   `deploy/helm/pvlogger/values.yaml`, `version` in `Chart.yaml`. Without
   the bump the release skips the image (that version already exists) and
   production keeps the old build. Before committing:
   `scripts/check-chart-tags.sh`, and each new tag must be free:
   `docker manifest inspect ghcr.io/ziswb/<module>:<version>` →
   `manifest unknown`.
2. **[you] Push**, wait for CI on `main`.
3. **[you] Tag** the bump commit: `git tag chart/vX.Y.Z <sha> && git push
   origin chart/vX.Y.Z`.
4. **[auto] `release.yml`** checks that the tag is on `main`, that
   `Chart.yaml` has its version and that every chart tag equals its
   Dockerfile's version, then publishes each pinned image not yet on GHCR
   and the chart as `oci://ghcr.io/ziswb/charts/pvlogger`.
5. **[you] Optional:** `scripts/scan-published-images.py` checks the
   published images with the private blocklist (security finding 65).
6. **Production** follows in infrastructure (section 2, step 7).

## 6. What Renovate does not cover

By hand, on an "update everything" request (UPGRADING.md, *Where versions
live* and *Procedure*): the CI tool versions and their checksums
(golangci-lint, kubeconform, helm-unittest, gitleaks, Helm), the JDK
language level, the test and dev Postgres (same major as production), the
Tilt settings. The CNPG/PostgreSQL server itself belongs to infrastructure.

## 7. When something fails

| What | What to do |
|---|---|
| `ci-ok` red on a PR | Fix on the branch or close the PR. |
| `release.yml` failed | A passing cause (registry, runner): rerun it, or start it by hand for the existing tag (*Run workflow*, input `tag`); versions already published are kept, so it only fills in what is missing. A fix in the repo: a new bump commit and a new chart version. |
| A released image is wrong | A new version; a released version is never re-pushed. |
| Production misbehaves after a deploy | Roll back in infrastructure: the previous chart version is still on GHCR. Then fix here and release a new version. |

## 8. Routine

- **Weekend, after Saturday's Renovate run:** merge the green PRs
  (section 4), decide on *Pending Approval*.
- **When something that ships was merged:** release (section 5), then merge
  the chart PR in infrastructure.

## 9. Reference

`renovate.json5`, `.github/dependabot.yml`, `.github/workflows/release.yml`,
`scripts/check-chart-tags.sh`, [UPGRADING.md](UPGRADING.md),
`deploy/helm/pvlogger/README.md` (chart versioning, upgrade notes), ADR-0003,
ADR-0024, ADR-0027, ADR-0028.
