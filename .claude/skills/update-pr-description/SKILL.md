---
name: update-pr-description
description: >
  Updates the GitHub PR description for the current branch based on the work
  done in the current Claude session. Use after any meaningful change to a PR
  (feature, fix, refactor, docs). Invoked automatically when Claude stops if
  an open PR exists for the current branch.
model: sonnet
---

# update-pr-description

Use this skill to rewrite the PR description so it accurately reflects what
was implemented during this session.

## Trigger

- Automatically at the end of any session where an open PR exists for the
  current branch
- Explicitly when the user says "update the PR description" or similar

## Workflow

### Step 1 — Gather context

Run in a **single parallel message**:

```bash
git rev-parse --abbrev-ref HEAD      # current branch
git log main..HEAD --oneline         # commits on this branch
git diff main...HEAD --stat          # files changed vs main
```

### Step 2 — Find the open PR

Use the REST API through `gh api`, never `gh pr` / `gh issue` or `gh api graphql`: Claude Code cloud sessions refuse GitHub GraphQL (403), which those commands use. `{owner}` and `{repo}` are placeholders `gh api` fills in from the current repository's remote.

The head owner comes from the branch's push remote, not from `{owner}`: with a fork as `origin` and an `upstream` remote, `gh api` resolves `{owner}/{repo}` to the upstream repository, which is the PR's base but not where the branch lives.

```bash
branch=$(git rev-parse --abbrev-ref HEAD)
remote=$(git config "branch.$branch.remote" || echo origin)
head_owner=$(git remote get-url "$remote" | sed -E 's#(\.git)?/?$##; s#.*[:/]([^/]+)/[^/]+$#\1#')
head=$(printf %s "$head_owner:$branch" | jq -sRr @uri)
gh api "repos/{owner}/{repo}/pulls?head=$head&state=open" \
  --jq 'if length > 0 then .[0] | {number, url: .html_url, body} else empty end'
```

If an open PR exists, keep its current `body` for Step 3 and proceed. If none is found, stop silently.

### Step 3 — Write the updated description

Synthesise the new body from two sources:
1. **Session context** — what was actually discussed and changed during this
   Claude session (the primary source of truth)
2. **Git context** — commit messages and changed files for completeness

Use this structure:

```markdown
## Summary

<1-3 bullet points: what changed and why — lead with the why>

## What changed

<Optional: additional detail if the summary bullets are not sufficient.
 Omit this section if the summary covers everything.>

🤖 Generated with [Claude Code](https://claude.com/claude-code)
```

Guidelines:
- Preserve any existing "Closes #N" or issue references from the current `body` read in Step 2: Step 4 replaces the whole description, and a dropped `Closes #N` leaves the issue open after merge
- One bullet per logical change — do not list individual files
- The description becomes the squash commit body, and the `commit-message` check reads it: unless the title carries `!`, write no line whose first letters are `BREAKING CHANGE` (or `BREAKING-CHANGE`, any case), even after a bullet, a backtick, `>` or `<!--`: put other words first, and never write a skip directive literally (`[skip ci]` and its variants, `[skip release]`), not even to describe one. Say "a skip directive" instead (`RELEASE.md`, "What a commit message may say")
- Do not invent claims about behaviour you have not observed in this session
- Keep it concise: a reviewer should understand the PR in under 30 seconds
- **Write each bullet as a single unbroken line — do not hard-wrap at 80 chars**, as continuation lines render as visible line breaks on GitHub

### Step 4 — Update the PR

Update the PR through the REST API:

```bash
cat > /tmp/pr_body.txt << 'ENDBODY'
<new body>
ENDBODY
gh api repos/{owner}/{repo}/pulls/<number> \
  --method PATCH \
  --raw-field body="$(cat /tmp/pr_body.txt)" \
  --jq '.html_url'
```

Report the PR URL back to the user.
