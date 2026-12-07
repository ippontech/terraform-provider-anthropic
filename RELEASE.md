# How a release is cut

Two workflows share the work:

- `testacc.yml` runs the acceptance tests against the real API, with the keys of the `acctest` environment, on every push to `main` (except the push of the release commit, told apart by its `chore(release):` subject and its content, `CHANGELOG.md` alone). They run after the merge because a pull request from a fork cannot read those keys. A push runs them and stops there: it releases nothing.
- `semantic-release.yml` runs once a day, at 07:23 UTC (08:23 in Paris in winter, 09:23 in summer), or on demand (`Actions > Semantic Release > Run workflow`, for a fix that cannot wait for the next morning). It first checks that a commit since the last tag would cut a version (the `pending` job runs the release's own commit analysis with the `.releaserc` rules, through `.github/semantic-release/next-release.mjs`), so a day of `chore` or `ci` merges runs no live test; then it runs the acceptance tests again from the head of `main`, and only if they pass semantic-release reads every commit since the last tag. A `feat`, `fix`, `perf`, `refactor`, `build` or `docs` commit, a `!` after the type, or a `git revert` of an already released commit, cuts one version for all of them, the highest bump winning: semantic-release pushes the `chore(release):` commit with `CHANGELOG.md`, the `v*` tag and the GitHub release, as a draft (`draftRelease` in `.releaserc`) that the signing job publishes once the archives are attached. The release commit carries its version alone, not the notes: a merged subject holding `[skip ci]` (or `[ci skip]`, `[no ci]`, `[skip actions]`, `[actions skip]`) would otherwise end up in the tagged commit's message, and GitHub would then skip the signing workflow on the tag push, leaving the version tagged and never signed. Other commit types (`chore`, `ci`, `test`, ...) cut nothing. A `!` after the type cuts a major on `feat`, `fix` and the types that otherwise cut nothing, but only a patch on `build`, `perf`, `refactor` and `docs`, whose own patch rule takes precedence over the analyzer's default breaking rule: title a breaking change `feat!:` or `fix!:` ([Major versions](#major-versions)). A `BREAKING CHANGE` line in a commit body cuts nothing by itself, and a major is released only once a maintainer has confirmed it ([What a commit message may say](#what-a-commit-message-may-say)). A commit scoped `deps` never cuts a major, whatever its body says: `chore(deps)` cuts nothing and `fix(deps)` a patch (`.releaserc`). A squash-merged dependency PR carries its description as the commit body, and upstream text in it must not decide the version ([`.github/renovate.md`](.github/renovate.md), "Release notes").
- The tag starts `goreleaser-release.yml`, which builds, signs and attaches the binaries to the draft without waiting for anyone, then publishes it (`release.mode: keep-existing` and `draft: false` in `.goreleaser.yml`): the Terraform Registry reads a release when it is published, and finds the assets there (see [Review the modules a release ships](#review-the-modules-a-release-ships) and [Protect the release credentials](#protect-the-release-credentials)).

A second scheduled run, at 12:23 UTC, is a retry: it cuts a version only if the day still has none. It catches a morning run that GitHub dropped (it schedules nothing at the top of the hour for that reason), one cancelled while it waited behind a push run, and one whose tests ran while a pull request merged: semantic-release then sees `main` ahead of the commit it tested, publishes nothing and exits green. Those commits ship at the retry, or at a manual run.

A red acceptance run publishes nothing: fix the cause, or, if the API itself was failing, re-run the failed jobs of that run, or start a manual run. `Actions > Acceptance Tests > Run workflow` still runs the tests alone, without releasing.

The push and manual runs of `testacc.yml` and the `acceptance-tests` job of `semantic-release.yml` share one `concurrency` group (`acceptance-tests-main`, no cancellation), so a single live test run exists at a time: a daily release that finds a push run testing waits for it, and when several commits land while a run is testing, only the newest waiting run starts. The group is on that job alone, so a release run that tests nothing (nothing to release, or the retry after a morning release) cancels no waiting push run. An intermediate commit then gets no acceptance run of its own; its changes are tested as part of the newer commit. The same rule drops a daily release run still waiting behind a push run when another push arrives; the retry run or a manual run cuts the release then. A running test is never cancelled to make room: the objects it had created would stay in the test workspace, since nothing deletes them afterwards, and no run of these two workflows asks for a cancellation. That only covers the project's own runs: a group name is shared by the whole repository, so the queue holds as long as no other run joins it ([Fork pull requests](#fork-pull-requests)).

GitHub disables a scheduled workflow after 60 days without activity on the repository; Renovate's weekly pull requests keep it alive, and the Actions UI says so if it ever happens.

## What a commit message may say

On `main`, a commit message is a pull request's title and description: the merge queue squashes with both and has no step to edit them. A reviewer approves the title and the diff, while the description can hold a line the rendered page hides (an HTML comment) and can be edited after the approval without a new review. Text nobody approved must therefore not steer a release, and three controls see to it:

- **Only the `!` of the title marks a breaking change.** `.releaserc` runs the commit analyzer and the release notes generator through `.github/semantic-release/reviewed-commits.mjs`, which hands them each commit message with its breaking-change keywords defused unless the title carries the marker (`feat!:`, `fix(scope)!:`). A `BREAKING CHANGE:` or `BREAKING-CHANGE:` line under an unmarked title (in a footer, a bullet, a table row or an HTML comment, in any letter case) neither raises the version nor adds a BREAKING CHANGES section to the notes and `CHANGELOG.md`. Under a marked title, the same line is the text of that section. `next-release.mjs` imports the same module, so the `pending` job and the release decide alike.
- **A major is never cut unattended.** When the analysis answers `major`, the `pending` job fails, before the live tests and before the App token is minted, unless the repository variable `MAJOR_RELEASE_CONFIRMED` (`Settings > Secrets and variables > Actions > Variables`) holds the major about to be cut, `2` for `v2.0.0`. The variable names one major, so it confirms nothing once that version is out. A run that fails this way means either that the major is due ([Cutting the release](#cutting-the-release)) or that a `!` title reached `main` by mistake: revert that pull request with GitHub's **Revert** button, adding to the revert PR's description the `This reverts commit <sha>.` line that the `pr-title` check asks for (the commit of GitHub's revert branch carries it), and the next run releases the rest. The release tooling leaves out a commit together with the later `Revert "<its title>"` (or `revert: <its title>`) commit that cancels it, so the reverted `!` no longer counts (the analyzer's own revert handling expects a `git revert` trailer and a title without the ` (#N)` suffix, which a revert merged through the queue never has). The revert must name the pull request it reverts, by the ` (#N)` its title quotes (`git revert`) or by the `Reverts owner/repo#N` line the Revert button writes in the description (keep that line; `Reverts #N` does for a `revert:` written by hand): a commit of the same title under another number, such as Renovate's weekly `fix(deps): update go dependencies`, is left alone, and so is everything when the revert names no number. Until one or the other, nothing is released, since a version covers every commit since the last tag.
- **The `commit-message` check reads the text for the reviewer** (`.github/workflows/commit-message.yml`, `check-commit-message.mjs`). It fails when the description has a line opening with a breaking-change keyword under a title without the `!`; when the title or the description holds a skip directive (GitHub's, which would skip the workflows of the push to `main`, the acceptance tests among them, or semantic-release's, which would leave the commit out of the release); or when the description holds a `This reverts commit <hash>` trailer under a title that is not a revert. It reads the raw description, HTML comments included, runs again whenever the title or the description is edited, and runs in the merge queue on the commits about to be pushed, which is the final text whatever was edited in between. It holds no secret. It must be a **required status check** of the `main` and `major-upgrades` rulesets (`Settings > Rules > Rulesets`, "Require status checks to pass", check `commit-message`): until it is, a failure does not block a merge.

The tests of the first control run in the `node-digest` job of `security.yml` (`node --test` in `.github/semantic-release`, with the real plugins and the `.releaserc` configuration).

## Review the modules a release ships

A maintainer merges each update of the root `go.mod`, which Renovate never merges on its own (`.github/renovate.md`, "Go modules"), and each one cuts a version. That merge is the last human decision before those modules ship signed to every user: nothing else waits for a maintainer, so review the modules there, before the merge, not after.

The signing job used to wait for a reviewer in the Actions UI. Releases queued up whenever several versions were cut in a row, the newest one was approved and the others rejected, and the numbering got holes (tags without binaries, GitHub releases without assets). The review at merge time already checks the same modules, so the wait only duplicated it; it was removed and the versions now publish in order, each one on its own run.

For each module an update changes, check that the new version is a published release of that module (a tag or release notes on its repository), and look for anything unexpected: a module nobody added on purpose, a version published a few days ago without notes, a repository that changed owner. `go.mod` lists every module compiled into the provider, indirect ones included.

The `dependency-changes` job of `goreleaser-release.yml` still writes on each run's summary page the `go.mod` lines that changed since the last release with signed binaries, as an audit trail: open it to see what a given version shipped without diffing tags by hand. A version that was tagged but never signed (signing failed, release deleted) does not count as a baseline; its changes are listed again, and the summary names it.

A signing run that fails for a transient reason (a module proxy error, a GitHub outage) can be re-run as is: it builds the same tag again, and the release stays a draft, which the registries never see, until it succeeds. Never re-sign or replace a version already published with binaries: the Terraform Registry asks to release a new version instead. A version that must not ship is withdrawn by deleting its GitHub release, still a draft when the signing never ran through (the tag stays: the tag ruleset forbids deleting it), and saying in the next release notes why the number was skipped.

Check that each version shows up on the [Terraform Registry](https://registry.terraform.io/providers/ippontech/anthropic/latest) a few minutes after its run turns green. If it does not, the Resync button on the provider's settings page in the Registry re-creates its webhook. The webhook fires when the release is published, which the signing job does last, with the assets already attached; a release published with no asset, as semantic-release did until the draft, depended on the Registry retrying.

# GPG Key Setup

The release workflow signs the provider checksums with a GPG key. This is required by the [Terraform Registry](https://registry.terraform.io) to verify the authenticity of provider binaries.

## Credentials storage

The GPG key (private key and passphrase) is stored in Ippon's Vaultwarden instance under the **Cloud & DevOps** organization under **Terraform Anthropic provider** folder.

## Generate a GPG key

```bash
gpg --full-generate-key
```

When prompted:

| Prompt | Value |
|--------|-------|
| Key type | `1` (RSA and RSA) |
| Key size | `4096` |
| Expiry | `0` (no expiration) |
| Name / Email | Your identity (visible in the Terraform Registry) |
| Passphrase | A strong passphrase |

## Retrieve the key ID

```bash
gpg --list-secret-keys --keyid-format LONG
```

The key ID is the part after `rsa4096/`:

```
sec   rsa4096/AAAA1111BBBB2222 2024-01-01 [SC]
             ^^^^^^^^^^^^^^^^^
             key ID
```

## Configure GitHub secrets

Add the following secrets to the **`release` environment** (`Settings > Environments > release > Environment secrets`), never at repository or organization level: a repository secret is readable by a workflow pushed on any branch. The environment itself is set up in [Protect the release credentials](#protect-the-release-credentials).

| Secret | Command to get the value |
|--------|--------------------------|
| `GPG_PRIVATE_KEY` | `gpg --armor --export-secret-keys YOUR_KEY_ID` |
| `GPG_PASSPHRASE` | The passphrase chosen during key generation |

## Register the public key in the Terraform Registry

Export the public key:

```bash
gpg --armor --export YOUR_KEY_ID
```

Then paste it in your Terraform Registry namespace:
`registry.terraform.io > Settings > GPG Keys > Add a GPG key`

A key added there is permanent: the Registry offers no way to delete or replace it, and it rejects a second import of the same key ID (checked on 2026-11-03). HashiCorp keeps every key on purpose so that the versions it signed stay verifiable ([Terraform Registry FAQ](https://developer.hashicorp.com/terraform/registry/faq)). Two consequences:

- the Registry serves the copy it received, so a change made to the key afterwards (adding an expiration, say) is invisible to `terraform init` and has no effect: the only way to change what the Registry verifies with is a new key, see [Rotate the key](#rotate-the-key);
- the key is generated without expiration (`Expiry: 0` above) because an expired key invalidates the versions it signed: the OpenPGP library both tools use (ProtonMail go-crypto) checks the key's expiration against the current time, not the signature date. Terraform only logs a warning in that case ([`checkDetachedSignature`](https://github.com/hashicorp/terraform/blob/main/internal/getproviders/package_authentication.go)), and OpenTofu prints one and warns that a future version will fail, failing already under `OPENTOFU_ENFORCE_GPG_EXPIRATION=true` ([`findSigningKey`](https://github.com/opentofu/opentofu/blob/main/internal/getproviders/package_authentication.go)); both checked on 2026-11-03. GnuPG also refuses to sign with an expired key, which would break the release workflow at the expiration date.

## Register the public key in the OpenTofu Registry

The OpenTofu Registry also lists the provider (`registry.opentofu.org/ippontech/anthropic`) and serves the same GitHub release assets. It checks their signature only when it holds the signing key: without one, `tofu init` installs the provider without verifying it, and a user who enforces verification with `OPENTOFU_ENFORCE_GPG_VALIDATION=true` cannot install it ([OpenTofu: provider signing](https://opentofu.org/docs/cli/plugins/signing)).

Submit the same public key with the [Submit new Provider Signing Key](https://github.com/opentofu/registry/issues/new?template=provider_key.yml) form of `opentofu/registry`:

| Field | Value |
|-------|-------|
| Provider Namespace | `ippontech` |
| Provider Name | `anthropic`, so the key validates this provider only: each provider of the organization signs with its own key, which confines a leaked key to one provider |
| Public Membership | the submitter must be a member of the `ippontech` GitHub organization, with the membership set to public |
| Provider GPG Key | the output of `gpg --armor --export YOUR_KEY_ID` |

Fill in the form in the GitHub web UI: the registry's automated validation parses the structured body the form generates, and it cannot read an issue opened through the API or `gh`.

When the key is rotated, add the new one to both registries, see [Rotate the key](#rotate-the-key). The Terraform Registry has no per-provider scope: every key registered for the `ippontech` namespace there validates every provider of the namespace.

## Rotate the key

Rotate the key when its private part may have leaked (a compromised laptop, a secret printed in a log, a Vaultwarden access that should not have existed) or when the maintainer who holds it leaves. The procedure adds a new key next to the old one: the old key is never removed from the Terraform Registry, since the versions it signed must stay verifiable, and the leaked key cannot be used to publish a release anyway, because publishing requires pushing a tag through the `release` environment, not only signing.

1. Generate a new key as in [Generate a GPG key](#generate-a-gpg-key) and store its private part, passphrase and revocation certificate in Vaultwarden, in the same folder as the old one, without deleting the old entry: it stays the record of which key signed the versions published so far.
2. Replace the `GPG_PRIVATE_KEY` and `GPG_PASSPHRASE` secrets of the `release` environment with the new key, from a file rather than the clipboard, so that no whitespace is altered:

   ```bash
   gpg --armor --export-secret-keys NEW_KEY_ID > private.asc
   gh secret set GPG_PRIVATE_KEY --env release --repo ippontech/terraform-provider-anthropic < private.asc
   shred -u private.asc
   ```

   Export outside the repository, or delete the file right after: `.asc` files are not ignored by git.
3. Add the new public key to the Terraform Registry as in [Register the public key in the Terraform Registry](#register-the-public-key-in-the-terraform-registry). The old key stays listed.
4. Submit the new public key to the OpenTofu Registry as in [Register the public key in the OpenTofu Registry](#register-the-public-key-in-the-opentofu-registry). Every registered key stays valid there too, so the old one still validates the versions it signed.
5. Publish a release (any `fix:` or `feat:` merge does) and check that `terraform init` and `tofu init` install it: the new key validates it on both registries.
6. If the private key leaked, publish its revocation certificate so that other users of OpenPGP stop trusting it, with `gpg --import <FINGERPRINT>.rev` followed by `gpg --send-keys OLD_KEY_ID` on a key server. The registries ignore revocations, so the versions already published keep installing; the revocation only protects uses of the key outside the registries.
7. Note the rotation date and its reason in the Vaultwarden entry of the old key.

# GitHub App Setup (Semantic Release)

The semantic-release workflow uses a GitHub App to push the `chore(release):` commit and tags directly to `main`, bypassing the branch ruleset (PR requirement with every conversation resolved, merge queue, and signed commits). Conversation resolution is required on `main` and `major/*` so that an open review thread, a bot finding included, blocks the merge: [#495](https://github.com/ippontech/terraform-provider-anthropic/pull/495) was merged with an unresolved finding that predicted the failure, and no release was cut for three days.

## Create the App

Go to your GitHub organization (or personal account) → **Settings** → **Developer settings** → **GitHub Apps** → **New GitHub App**

Fill in:

| Field | Value |
|-------|-------|
| Name | e.g. `tf-provider-anthropic-semrel` |
| Homepage URL | Your repository URL (required, unused) |
| Webhooks | Uncheck **Active** |

**Repository permissions** (set to Read & write unless noted):

| Permission | Access |
|------------|--------|
| Contents | Read & write |
| Issues | Read & write |
| Pull requests | Read & write |
| Metadata | Read only (mandatory) |

`semantic-release.yml` requests exactly these three write permissions when it mints the token (`permission-*` inputs of `actions/create-github-app-token`). A permission added to the App later does not reach the token, and if the App lacks one of the three, the token step fails.

Click **Create GitHub App**.

## Generate a private key

On the app's settings page, scroll to **Private keys** → **Generate a private key**. A `.pem` file will download — store it securely (e.g. in Vaultwarden under **Terraform Anthropic provider**).

## Note the App ID

The **App ID** (a number) is shown at the top of the app's settings page.

## Install the App on the repository

On the app's settings page → **Install App** → select your org/account → **Only select repositories** → pick this repository → **Install**.

## Configure GitHub secrets

Add the following secrets to the **`semantic-release` environment** (`Settings > Environments > semantic-release > Environment secrets`), never at repository or organization level, for the same reason as the GPG key:

| Secret                   | Value                                      |
|--------------------------|--------------------------------------------|
| `SEMREL_APP_ID`          | The numeric App ID from the previous step  |
| `SEMREL_APP_PRIVATE_KEY` | The full contents of the `.pem` file       |

## Add the App as a bypass actor in the main branch ruleset

This allows the App to push directly to `main` without going through the PR/merge queue flow and without GPG-signed commits.

1. Go to **Settings** → **Rules** → **Rulesets**
2. Click the ruleset that applies to `main`
3. Scroll to **Bypass list** → click **Add bypass**
4. Select type **GitHub App**, search for and select the app created above
5. Set the bypass mode to **Always**
6. Save

# Protect the release credentials

The GPG key signs what every user installs, and the App bypasses the `main` ruleset. Write access to the repository must not be enough to use either: a collaborator, or a stolen collaborator token, can push a workflow file on a new branch, and that workflow receives every repository secret; and any write collaborator can push a `v*` tag on an arbitrary commit, which starts the release job. Three settings close this; a fourth keeps a fork pull request from cancelling or delaying a release ([Fork pull requests](#fork-pull-requests)). The workflows already declare the environments, so they keep working at every step of the setup below (a job falls back to the repository secret while its environment has none).

## Environments

Create two environments (`Settings > Environments > New environment`):

| Environment | Used by | Deployment branches and tags | Secrets |
|---|---|---|---|
| `release` | `goreleaser-release.yml` | **Selected branches and tags**, one tag rule `v*` and no branch rule | `GPG_PRIVATE_KEY`, `GPG_PASSPHRASE` |
| `semantic-release` | `semantic-release.yml` | **Selected branches and tags**, one branch rule `main` | `SEMREL_APP_ID`, `SEMREL_APP_PRIVATE_KEY` |
| `acctest` (already set up) | `testacc.yml`, which `semantic-release.yml` calls before releasing | **Selected branches and tags**, one branch rule `main` | `ANTHROPIC_API_KEY`, `ANTHROPIC_ADMIN_API_KEY`, `ANTHROPIC_MULTI_WORKSPACE_API_KEY` |

On `release`, leave **Required reviewers** unticked: the modules are reviewed when their update is merged ([Review the modules a release ships](#review-the-modules-a-release-ships)), and a reviewer at signing time only queued the releases up. The tag rule is what keeps the key away from any other ref. Leave **Allow administrators to bypass** unticked.

Then **delete the four secrets at repository level** (`Settings > Secrets and variables > Actions`), and check that no organization secret carries them. Until they are deleted, the environments protect nothing.

## Caches

A job that holds one of these secrets restores no Actions cache. A cache entry saved on `main` can be restored by every later run on `main` and on tags, whatever the workflow that saved it: a compromised action in any job on `main`, such as the automerged actions of the weekly `govulncheck.yml` run, could save module sources that a job holding the keys then compiles, and Go does not re-hash extracted module sources. `goreleaser-release.yml` and both jobs of `testacc.yml` therefore set `cache: false` on `actions/setup-go` and download the modules from `proxy.golang.org`, checked against `go.sum`. `semantic-release.yml` sets no cache and installs from the lockfile with `npm ci`, which checks every package against its integrity hash. A new job that holds a secret follows the same rule.

## Fork pull requests

The `concurrency` groups of the release (`semantic-release`, `acceptance-tests-main`) are names any workflow run of the repository can use, whatever its workflow, ref or event. `cancel-in-progress: false` binds only the run that declares it: a run that joins a group with `cancel-in-progress: true` cancels the run in progress there, and any run that joins a group replaces the one waiting in it. A pull request run reads every workflow file from the pull request itself, so a pull request can make one of its runs join either group, and cancel, replace or delay the acceptance tests and the release, on every push to it: by adding a `concurrency` block to a workflow that runs on pull requests (`provider.yml`, `security.yml`, `terraform.yml`, `goreleaser-check.yml`, `govulncheck.yml`), or without touching any such block, by adding a `pull_request` trigger to `semantic-release.yml` or `testacc.yml`, whose own blocks then apply, or by calling `testacc.yml` from a workflow renamed `Acceptance Tests`. It reads no secret and changes nothing a release ships, but it can hold releases back, leave the objects of a cancelled test run in the test workspace, and stop a publication between the release commit, the tag and the draft release.

No workflow file can prevent this, since the group names are readable and cancellations print them on the run page. The control is that no run from a fork starts before a maintainer has read its workflow files:

1. `Settings > Actions > General > Approval for running fork pull request workflows from contributors`: select **Require approval for all external contributors**. The default, first-time contributors only, lets anyone with one merged pull request run a modified workflow unreviewed.
2. Before clicking **Approve and run** on a fork pull request, open its **Files changed** tab and filter on `.github/`. Do not approve a run whose pull request lets one of its runs reach either group: a `concurrency` block added or changed (a literal name, or an expression that can evaluate to one), a trigger added to `semantic-release.yml` or `testacc.yml`, a workflow's `name` changed, or a `uses:` that calls `testacc.yml` or a reusable workflow of another repository. Ask for the change to be removed, or close the pull request. The approval covers one push: each later push waits again, and gets the same check.

The setting exempts the repository's members and owners and every member of the `ippontech` organization, with or without write access here: their pull requests, from a fork included, run without approval. The control therefore covers people outside Ippon only.

If a run was cancelled anyway: close the pull request, delete what the cancelled tests left in `terraform-tests`, and, when the `release` job itself was cancelled, compare the head of `main`, the newest `v*` tag and the draft releases before starting another release run, since semantic-release pushes the three one after the other.

## Tag ruleset

Create a tag ruleset (`Settings > Rules > Rulesets > New ruleset > New tag ruleset`):

1. Name it `release-tags`, enforcement **Active**.
2. Target tags: include by pattern `v*`.
3. Rules: **Restrict creations**, **Restrict updates**, **Restrict deletions**.
4. Bypass list: the semantic-release App only, mode **Always**. No role, team or collaborator.

semantic-release keeps tagging releases; nobody else can create, move or delete a `v*` tag.

## Check

1. Push a branch with a workflow that prints `${{ secrets.GPG_PASSPHRASE != '' }}`: it must print `false`. Delete the branch.
2. From a collaborator account, `git push origin <any-commit>:refs/tags/v9.9.9`: GitHub must refuse it.
3. On the next release, the `goreleaser-release` run starts its signing job on its own, with the secrets of `release`.
4. From an account without write access that already has a merged pull request, open a pull request from a fork: its workflow runs must wait for **Approve and run**.

The release job also refuses a tagged commit that is not on `main` (`git merge-base --is-ancestor`). That check is defence in depth only: a tag-triggered run reads its workflow file from the tagged commit, so whoever can tag an arbitrary commit can remove the check too.

# Major versions

Breaking changes are batched into a single major release, at most once a year, as HashiCorp recommends ([provider versioning best practices](https://developer.hashicorp.com/terraform/plugin/best-practices/versioning)). Between two majors, breaking changes accumulate on a long-lived staging branch, the way the Google provider stages them on `FEATURE-BRANCH-major-release-X.0.0` ([Magic Modules: make a breaking change](https://googlecloudplatform.github.io/magic-modules/breaking-changes/make-a-breaking-change/)). The staging branch never releases anything: semantic-release only runs on `main` (see `.github/workflows/semantic-release.yml`) and `.releaserc` pins `branches` to `["main"]`, so no branch name can accidentally match one of semantic-release's default release branches (`next`, `next-major`, `beta`, `alpha`, `N.x`).

The first major planned this way is 2.0.0; candidates are the issues labelled as breaking changes, e.g. [#187](https://github.com/ippontech/terraform-provider-anthropic/issues/187) and [#91](https://github.com/ippontech/terraform-provider-anthropic/issues/91).

## Staging branch

1. Create `major/2.0.0` from `main`, at a commit that contains `.golangci.yml`. Do **not** add it to the semantic-release workflow trigger or to `.releaserc`. The lint job compares a PR into `major/2.0.0` with that branch, so a sync from `main` (step 4) counts every `main` commit since the last sync as new code: each must have been linted with `.golangci.yml` in its own PR, which holds for every commit after the one that added the file. A staging branch created earlier would fail its first sync on lines the sync did not write.
2. The `major-upgrades` ruleset (`refs/heads/major/*`) requires the same status checks as `main` and a pull request with every conversation resolved, but no merge queue. Its pull request rule must allow the **Merge** method, and it must **not** require linear history: syncs from `main` (step 4) are merge commits. Because the CI workflows only run on `pull_request` and `merge_group`, a direct push never carries status checks and is rejected, so every change to the branch, syncs included, goes through a PR. The repository therefore keeps **Allow merge commits** enabled alongside squash; this does not weaken `main`, whose ruleset restricts merges to squash on its own.
3. Open every breaking-change PR against `major/2.0.0`. Squash-merge it with a `feat!:` / `fix!:` title, and in its description a `BREAKING CHANGE:` footer that states what changed and how to migrate; without the `!` of the title, the footer is ignored ([What a commit message may say](#what-a-commit-message-may-say)). Not with the `deps` scope, which never cuts a major: a breaking dependency migration such as the SDK v2 one takes another scope (`feat(sdk)!:`). That text is what ends up in the 2.0.0 release notes, so write it for users, not for reviewers.
4. Keep the branch in sync with `main` at least after every release on `main`: open a PR `main` → `major/2.0.0` (from a throwaway `sync/major-2.0.0` branch if conflicts need resolving) and merge it with a **merge commit**, never squash. Resolve conflicts in favour of the breaking change, never by reverting it. The merge keeps `main`'s commits as ancestors, which is what lets the final merge below go through cleanly.
5. Write the upgrade guide as you go, in `templates/guides/version_2_upgrade.md.tmpl` on the staging branch, one section per breaking change. Every `BREAKING CHANGE:` footer should have a matching section.

## Cutting the release

1. Merge `main` into `major/2.0.0` one last time and make sure `make` and `make terraform-test` pass there.
2. Temporarily edit the `main` ruleset (`Settings > Rules > Rulesets`): add **Merge** to the allowed merge methods of the pull request rule, untick **Require linear history**, and disable the **merge queue** rule (it squashes). A squash would flatten every breaking-change commit into one message, losing the `BREAKING CHANGE:` footers that drive the version bump and the notes.
3. Set the repository variable `MAJOR_RELEASE_CONFIRMED` to `2` (`Settings > Secrets and variables > Actions > Variables`): without it, the release run fails rather than cut a major. Set it before the merge, so that no scheduled run falls in between and fails; it confirms nothing until a major is computed.
4. Open a PR `major/2.0.0` → `main` and merge it with a **merge commit**. Then wait for the scheduled run or start one by hand. semantic-release analyses every commit since the last `v1.x` tag, finds the `!` titles and their `BREAKING CHANGE:` footers, publishes a single `v2.0.0` and lists each breaking change in the release notes and in `CHANGELOG.md`.
5. Restore the `main` ruleset (squash only, linear history, merge queue) and delete `major/2.0.0`.

If a `1.x` maintenance line is needed after 2.0.0, create `1.x` from the last `v1.*` tag, add it to the workflow trigger and to `.releaserc` (`"branches": ["1.x", "main"]`); semantic-release then restricts it to `1.*` versions and refuses anything that would collide with `main`. Three guards admit `main` only and must be widened at the same time, or `1.x` gets no release and no signed artifacts: add a `1.x` branch rule to the deployment branches of the `semantic-release` environment and of the `acctest` environment, whose acceptance tests every release waits for (`Settings > Environments`), and extend the "Check the tagged commit is on main" step of `goreleaser-release.yml` to accept a commit on `1.x` as well.

Pre-releases (`2.0.0-beta.N`, the approach the AWS provider used on `release/6.0.0-beta`) are deliberately not part of this process: they would require `@semantic-release/git` to commit `CHANGELOG.md` on the staging branch, which conflicts on every sync with `main`. Revisit only if users ask to test a beta from the Registry.
