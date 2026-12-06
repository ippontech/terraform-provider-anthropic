// Run after `npm ci`, from this directory: node --test
// The analyzer and the notes generator are the real plugins, with the .releaserc configuration.

import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";
import { hasBreakingMarker, reviewedMessage, titleAndDescription, violations } from "./commit-message.mjs";
import { analyzeCommits, generateNotes } from "./reviewed-commits.mjs";

const PLUGIN = "./.github/semantic-release/reviewed-commits.mjs";
const releaserc = JSON.parse(readFileSync(new URL("../../.releaserc", import.meta.url), "utf8"));
const pluginConfig = releaserc.plugins.find((plugin) => Array.isArray(plugin) && plugin[0] === PLUGIN)[1];

// Every way a description can carry a note the parser reads, and some it does not read today.
const HIDDEN_NOTES = {
  footer: "Body.\n\nBREAKING CHANGE: everything",
  hyphen: "Body.\n\nBREAKING-CHANGE: everything",
  "lower case": "Body.\n\nbreaking change: everything",
  "no colon": "Body.\n\nBREAKING CHANGE everything",
  bullet: "* BREAKING CHANGE: everything",
  "table row": "| BREAKING CHANGE: everything |",
  indented: "   BREAKING CHANGE: everything",
  "html comment": "Body.\n\n<!--\nBREAKING CHANGE: everything\n-->",
  "html comment on one line": "<!-- BREAKING CHANGE: everything -->",
  "windows line ends": "Body.\r\n\r\nBREAKING CHANGE: everything\r\n",
};
const TYPES = ["feat", "fix", "chore", "ci", "test", "docs", "refactor", "fix(deps)", "chore(deps)", "feat(agents)"];
const WITHOUT_NOTE = { feat: "minor", fix: "patch", chore: null, ci: null, test: null, docs: "patch", refactor: "patch", "fix(deps)": "patch", "chore(deps)": null, "feat(agents)": "minor" };

function context(...messages) {
  return {
    commits: messages.map((message, index) => ({ hash: String(index).padStart(40, "0"), message, committerDate: "2026-12-06" })),
    logger: { log() {} },
    cwd: process.cwd(),
    lastRelease: { gitTag: "v1.0.0", version: "1.0.0" },
    nextRelease: { gitTag: "v1.1.0", version: "1.1.0" },
    options: { repositoryUrl: "https://github.com/ippontech/terraform-provider-anthropic" },
  };
}

test(".releaserc runs the analysis and the notes through reviewed-commits.mjs only", () => {
  const names = releaserc.plugins.map((plugin) => (Array.isArray(plugin) ? plugin[0] : plugin));
  assert.ok(names.includes(PLUGIN));
  assert.ok(!names.includes("@semantic-release/commit-analyzer"));
  assert.ok(!names.includes("@semantic-release/release-notes-generator"));
});

test("a note in the body never raises the bump of a title without the marker", async () => {
  for (const type of TYPES) {
    for (const [name, body] of Object.entries(HIDDEN_NOTES)) {
      const message = `${type}: add a thing (#12)\n\n${body}`;
      assert.equal(await analyzeCommits(pluginConfig, context(message)), WITHOUT_NOTE[type], `${type}, ${name}`);
      assert.doesNotMatch(await generateNotes(pluginConfig, context(message)), /BREAKING/i, `${type}, ${name}`);
    }
  }
});

test("a keyword in the title alone is no marker", async () => {
  const message = "BREAKING CHANGE: everything\n\nfeat: add a thing";
  assert.notEqual(await analyzeCommits(pluginConfig, context(message)), "major");
});

test("the marker of the title cuts a major, with the note of the body in the release notes", async () => {
  for (const title of ["feat!: drop the old attribute (#12)", "fix(agents)!: drop the old attribute (#12)", "chore!: drop the old attribute (#12)"]) {
    assert.equal(await analyzeCommits(pluginConfig, context(title)), "major", title);
    const withNote = `${title}\n\nBREAKING CHANGE: \`old\` is removed, use \`new\`.`;
    assert.equal(await analyzeCommits(pluginConfig, context(withNote)), "major", title);
    const notes = await generateNotes(pluginConfig, context(withNote));
    assert.match(notes, /BREAKING CHANGES/);
    assert.match(notes, /`old` is removed, use `new`\./);
  }
});

// The patch rule .releaserc gives these types outranks the analyzer's default breaking rule (RELEASE.md).
test("the deps scope and the patch-only types still never cut a major", async () => {
  assert.equal(await analyzeCommits(pluginConfig, context("refactor!: drop the old attribute")), "patch");
  assert.equal(await analyzeCommits(pluginConfig, context("docs!: drop the old attribute")), "patch");
  assert.equal(await analyzeCommits(pluginConfig, context("fix(deps)!: bump the SDK")), "patch");
  assert.equal(await analyzeCommits(pluginConfig, context("chore(deps)!: bump the SDK")), null);
});

test("one marked commit among others decides for all", async () => {
  assert.equal(await analyzeCommits(pluginConfig, context("fix: a\n\nBREAKING CHANGE: no", "feat!: b", "chore: c")), "major");
  assert.equal(await analyzeCommits(pluginConfig, context("fix: a\n\nBREAKING CHANGE: no", "feat: b", "chore: c")), "minor");
});

test("hasBreakingMarker reads the first line only", () => {
  assert.ok(hasBreakingMarker("feat!: a"));
  assert.ok(hasBreakingMarker("feat(scope)!: a\n\nbody"));
  assert.ok(!hasBreakingMarker("feat: a\n\nfeat!: b"));
  assert.ok(!hasBreakingMarker("feat: a! b"));
  assert.ok(!hasBreakingMarker('Revert "feat!: a"'));
});

test("reviewedMessage leaves a message without a keyword untouched", () => {
  const message = "feat: a (#1)\n\nCloses #2. Not a breaking\nchange at all.";
  assert.equal(reviewedMessage("feat: a (#1)\n\nCloses #2."), "feat: a (#1)\n\nCloses #2.");
  assert.doesNotMatch(reviewedMessage(message), /BREAKING[\s-]+CHANGE/i);
});

test("violations: breaking-change lines need the marker of the title", () => {
  for (const [name, body] of Object.entries(HIDDEN_NOTES)) {
    assert.equal(violations("feat: add a thing", body).length, 1, name);
    assert.deepEqual(violations("feat!: add a thing", body), [], name);
  }
  assert.equal(violations("docs: explain", "`BREAKING CHANGE:` footers are ignored").length, 1);
  assert.deepEqual(violations("docs: explain", "This is not a breaking change.\nA `BREAKING CHANGE` footer is ignored."), []);
  assert.deepEqual(violations("feat: add a thing", null), []);
  assert.deepEqual(violations("feat: add a thing", ""), []);
});

test("violations: skip directives are refused wherever they are", () => {
  const directives = ["[skip ci]", "[ci skip]", "[no ci]", "[skip actions]", "[actions skip]", "[SKIP CI]", "[skip release]", "[release skip]", "[skip  release]", "skip-checks: true", "Skip-Checks:true"];
  for (const directive of directives) {
    assert.equal(violations("chore: tidy", `Body.\n\n<!--\n${directive}\n-->`).length, 1, directive);
    if (directive.startsWith("[")) {
      assert.equal(violations(`chore: tidy ${directive}`, "").length, 1, directive);
      assert.equal(violations("feat!: tidy", `Body ${directive}.`).length, 1, directive);
    }
  }
  assert.deepEqual(violations("ci: skip the live tests on forks", "The job is skipped when skip-checks is unset; CI runs as before."), []);
});

test("violations: a revert trailer needs a revert title", () => {
  const trailer = "This reverts commit 0123456789abcdef0123456789abcdef01234567.";
  assert.equal(violations("chore: tidy", `Body.\n\n${trailer}`).length, 1);
  assert.deepEqual(violations('Revert "feat: add a thing (#12)"', trailer), []);
  assert.deepEqual(violations("revert: feat: add a thing", trailer), []);
});

test("titleAndDescription splits a squash commit message", () => {
  assert.deepEqual(titleAndDescription("feat: a (#1)\n\nBody.\n\nBREAKING CHANGE: x\n"), { title: "feat: a (#1)", description: "\nBody.\n\nBREAKING CHANGE: x" });
  assert.equal(violations(...Object.values(titleAndDescription("feat: a (#1)\n\nBREAKING CHANGE: x"))).length, 1);
});
