// The semantic-release plugin .releaserc lists in place of @semantic-release/commit-analyzer and
// @semantic-release/release-notes-generator. It runs both, with the options .releaserc gives under
// `commitAnalyzer` and `releaseNotesGenerator`, on commit messages passed through `reviewedMessage`
// (commit-message.mjs): a breaking-change note in a commit body counts only when the title carries
// the `!` marker, for the version bump and for the BREAKING CHANGES section of the notes alike.
// A commit and the squashed `Revert "<its title>"` that cancels it are left out of both first
// (`withoutRevertedPairs`).
// next-release.mjs imports `analyzeCommits` from here, so the `pending` job and the release decide
// the same way.

import { analyzeCommits as analyze } from "@semantic-release/commit-analyzer";
import { generateNotes as generate } from "@semantic-release/release-notes-generator";
import { reviewedMessage, withoutRevertedPairs } from "./commit-message.mjs";

function reviewed(context) {
  return { ...context, commits: withoutRevertedPairs(context.commits).map((commit) => ({ ...commit, message: reviewedMessage(commit.message) })) };
}

export async function analyzeCommits({ commitAnalyzer = {} }, context) {
  return analyze(commitAnalyzer, reviewed(context));
}

export async function generateNotes({ releaseNotesGenerator = {} }, context) {
  return generate(releaseNotesGenerator, reviewed(context));
}
