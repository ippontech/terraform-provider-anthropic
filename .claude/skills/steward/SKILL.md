---
name: steward
description: House rules for looking after an open pull request in this repository (failing checks, merge conflicts, review comments). Read by the `/ship` and `/steward` watch, by PR Steward and by cloud sessions that follow a pull request.
user-invocable: false
disable-model-invocation: true
---

`CLAUDE.md` holds the repository's conventions and stays the reference. The rules below are the ones that matter while a pull request is being brought to green.

## What to work on

- Work on failing checks, merge conflicts and review findings that are real: reproduce or trace a finding in the code before fixing it.
- Leave to the author: a security finding, a change that would be breaking (those target `major/2.0.0`, not `main`), and any ask larger than the pull request's scope, such as a refactor or a schema change. Say what you found and stop there.
- Keep the pull request title a [conventional commit](https://www.conventionalcommits.org/) (`feat:`, `fix:`, `docs:`, `refactor:`, `test:`, `ci:`, `chore:`). Pull requests are squash-merged, so the title becomes the commit that semantic-release reads to decide the next version.

## Before pushing a fix

- For a change to Go or Terraform files, run `make`, then `pre-commit run -a` where it is installed. `make` formats, lints, runs the unit tests and regenerates `docs/`, which the `generate` check compares with the committed files.
- Edit `templates/` and `examples/`, never `docs/` by hand: `make generate` overwrites it.
- Fix lint findings only on lines the pull request changes. The linter reports only code that differs from `origin/main`, and the catch-up of older findings is a separate change.

## Tests that stay off

Run only tests that need no credentials: `make test`, `make terraform-test-mock`, `make terraform-validate`, `make terraform-fmt-check`.

Leave these to CI, which runs them after merge:

- `make testacc`, anything with `TF_ACC=1`, and `make terraform-test`: they create real objects with real keys.
- Every test or probe that uses the OAuth bearer or Workload Identity Federation (`federation/`, `serviceaccounts/`): the only token available belongs to a production organization, where these objects can be archived but never deleted.

A check that fails only in those live jobs cannot be reproduced here: report it to the author with the failing log lines.

Never read, source or print `.env`: it holds credentials.
