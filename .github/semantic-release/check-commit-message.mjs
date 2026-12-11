// Fails when the text that becomes a commit message on the target branch holds a release-control
// token its title does not justify (commit-message.mjs, `violations`), for the `commit-message`
// workflow. It reads the event GitHub hands the job, never an interpolated string:
//
// - `pull_request`: the title and the raw description, HTML comments included; the workflow runs
//   again when either is edited.
// - `merge_group`: the message of every commit the merge queue is about to push, which is the
//   final text, whatever was edited after the last pull request run.
//
// Run it from the repository root: node .github/semantic-release/check-commit-message.mjs

import { execFileSync } from "node:child_process";
import { readFileSync } from "node:fs";
import { titleAndDescription, violations } from "./commit-message.mjs";

const RECORD = "\u001e";
const FIELD = "\u001f";

function candidates(eventName, event) {
  if (eventName === "pull_request") {
    const { number, title, body } = event.pull_request;
    return [{ label: `pull request #${number}`, title, description: body ?? "" }];
  }
  if (eventName === "merge_group") {
    const { base_sha: base, head_sha: head } = event.merge_group;
    if (!/^[0-9a-f]{40,64}$/.test(base) || !/^[0-9a-f]{40,64}$/.test(head)) {
      throw new Error("merge_group event without base_sha and head_sha");
    }
    return execFileSync("git", ["log", `--format=%H${FIELD}%B${RECORD}`, `${base}..${head}`], { encoding: "utf8", maxBuffer: 64 * 1024 * 1024 })
      .split(RECORD)
      .map((record) => record.trim())
      .filter(Boolean)
      .map((record) => {
        const [hash, ...message] = record.split(FIELD);
        return { label: `commit ${hash.slice(0, 12)}`, ...titleAndDescription(message.join(FIELD)) };
      });
  }
  throw new Error(`unsupported event: ${eventName}`);
}

const checked = candidates(process.env.GITHUB_EVENT_NAME, JSON.parse(readFileSync(process.env.GITHUB_EVENT_PATH, "utf8")));
if (checked.length === 0) {
  throw new Error("nothing to check: the event names no title and no commit");
}

let failed = false;
for (const { label, title, description } of checked) {
  for (const reason of violations(title, description)) {
    failed = true;
    // `::error::` takes one line; the reason quotes author text through JSON.stringify, so it has none of its own.
    console.log(`::error title=Commit message::${label}: ${reason.replace(/[\r\n]+/g, " ")}`);
  }
}
if (failed) {
  console.log("The title and the description become the squash commit message, which the release tooling and GitHub read (RELEASE.md, \"What a commit message may say\").");
  process.exit(1);
}
console.log(`Checked ${checked.length} message(s): nothing to report.`);
