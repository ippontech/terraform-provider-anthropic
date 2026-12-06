// What a commit message may tell the release tooling, and what it may not. No dependency: the
// `commit-message` workflow runs check-commit-message.mjs with the runner's Node.js, without `npm ci`.
//
// On `main` a commit message is a pull request's title (first line) and its description (the
// rest): the merge queue squashes with both and offers no step to edit them. A reviewer reads the
// title and the diff; the description can hide a line in an HTML comment, or change after the
// approval without a new review. So the only breaking-change signal the release tooling accepts is
// the `!` of the title (`feat!:`, `fix(scope)!:`). A `BREAKING CHANGE:` line of the description
// counts, and reaches the release notes, only under such a title.

// The `breakingHeaderPattern` of conventional-changelog-conventionalcommits (src/utils.js).
const BREAKING_HEADER = /^(\w*)(?:\((.*)\))?!: (.*)$/;

// Wider than the parser's own note pattern (`^[\s|*]*(BREAKING CHANGE|BREAKING-CHANGE)[:\s]+`,
// case-insensitive, conventional-commits-parser regex.js): any run of blanks or dashes between the
// two words, anywhere in the text.
const BREAKING_KEYWORD = /(BREAKING)[\s-]+(CHANGE)/gi;

// A line that opens with the keyword after anything but a letter or a digit: the parser's own
// prefixes (blanks, `|`, `*`), and also `<!--`, `>`, `-`, a backtick. The keyword must end there:
// the `### ⚠ BREAKING CHANGES` heading of upstream release notes, which Renovate quotes in a
// reviewed pull request, is no note for the parser either.
const BREAKING_LINE = /^[^\p{L}\p{N}]*BREAKING[\s-]+CHANGE(?![\p{L}\p{N}])/iu;

// GitHub skips the workflows of a push whose head commit message holds one of the first five
// (testacc.yml on `main`), or the `skip-checks: true` trailer; semantic-release leaves out of its
// analysis a commit holding one of the last two (lib/definitions/plugins.js).
const SKIP_DIRECTIVES = [
  /\[skip ci]/i,
  /\[ci skip]/i,
  /\[no ci]/i,
  /\[skip actions]/i,
  /\[actions skip]/i,
  /^skip-checks:\s*true\s*$/im,
  /\[skip\s+release]/i,
  /\[release\s+skip]/i,
];

// The trailer `git revert` writes. Under a `Revert "..."` title the parser's `revertPattern` reads
// the hash and drops that commit from the release analysis and the notes.
const REVERT_TRAILER = /This reverts commit \w+/i;
const REVERT_HEADER = /^(?:Revert|revert:)\s/i;

// The title of a revert once squashed by the merge queue: `Revert "<title>" (#N)`, which GitHub's
// Revert button writes from the pull request title (so without the ` (#M)` of the reverted commit;
// `git revert` quotes the commit subject, with it), or the conventional `revert: <title> (#N)`.
const SQUASHED_REVERTS = [/^Revert "(.+)"(?: \(#\d+\))?$/, /^revert: "?(.+?)"?(?: \(#\d+\))?$/];
const PR_NUMBER = / \(#\d+\)$/;

// The title a revert names, without a trailing pull request number; undefined for any other commit.
function revertedTitle(header) {
  for (const pattern of SQUASHED_REVERTS) {
    const match = header.match(pattern);
    if (match) {
      return match[1].replace(PR_NUMBER, "");
    }
  }
  return undefined;
}

function split(message) {
  const [header = "", ...rest] = message.trim().split(/\r?\n/);
  return { header, body: rest.join("\n") };
}

// True when the first line carries the `!` that marks a breaking change.
export function hasBreakingMarker(message) {
  return BREAKING_HEADER.test(split(message).header);
}

// The message as the commit analyzer and the notes generator may read it: unchanged under a title
// with the `!` marker, and otherwise with every breaking-change keyword after the first line
// defused (an underscore between its two words), so the parser finds no note in it. The first line
// stays as written: the parser reads no note from it, and it is the entry of the release notes.
export function reviewedMessage(message) {
  if (hasBreakingMarker(message)) {
    return message;
  }
  const end = message.search(/\r?\n/);
  if (end === -1) {
    return message;
  }
  return message.slice(0, end) + message.slice(end).replace(BREAKING_KEYWORD, "$1_$2");
}

// The commits without the pairs a squashed revert cancels: a commit titled `Revert "<title>"` (or
// `revert: <title>`) and the nearest older commit whose title is <title>, both compared without
// their trailing ` (#N)`. The parser's
// own revert handling needs the `This reverts commit <hash>.` trailer and a title without the
// ` (#N)` the merge queue appends, so it never matches a revert merged here; without this, a `!`
// title merged by mistake would call for a major for ever. A revert of a revert cancels the
// revert, and the first commit counts again. `commits` is newest first, as `git log` and
// semantic-release give them; a revert whose target is not in the list is kept.
export function withoutRevertedPairs(commits) {
  const dropped = new Set();
  commits.forEach((commit, index) => {
    if (dropped.has(index)) {
      return;
    }
    const title = revertedTitle(split(commit.message).header);
    if (title === undefined) {
      return;
    }
    const target = commits.findIndex((older, at) => at > index && !dropped.has(at) && split(older.message).header.replace(PR_NUMBER, "") === title);
    if (target !== -1) {
      dropped.add(index);
      dropped.add(target);
    }
  });
  return commits.filter((_, index) => !dropped.has(index));
}

// The reasons a pull request title and description (or a commit message, split the same way) must
// not reach `main` as they are; empty when they may.
export function violations(title, description) {
  const found = [];
  const text = `${title}\n${description ?? ""}`;
  const lines = (description ?? "").split(/\r?\n/);

  if (!hasBreakingMarker(title)) {
    lines
      .map((line, index) => ({ line, number: index + 1 }))
      .filter(({ line }) => BREAKING_LINE.test(line))
      .forEach(({ line, number }) => {
        found.push(
          `description line ${number} opens with a breaking-change keyword (${JSON.stringify(line.trim().slice(0, 80))}), ` +
            "but the title has no `!` after its type. Reword the line, or mark the title (`feat!:`) if the change is breaking.",
        );
      });
  }

  SKIP_DIRECTIVES.filter((directive) => directive.test(text)).forEach((directive) => {
    found.push(`the title or description holds a skip directive (${directive.source}): it would skip the workflows or the release of the merge commit.`);
  });

  if (REVERT_TRAILER.test(description ?? "") && !REVERT_HEADER.test(title)) {
    found.push('the description holds a "This reverts commit <hash>" trailer, but the title does not start with `Revert "` or `revert:`.');
  }

  return found;
}

// Splits a commit message into the title and description `violations` takes.
export function titleAndDescription(message) {
  const { header, body } = split(message);
  return { title: header, description: body };
}
