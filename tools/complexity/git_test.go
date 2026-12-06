// Copyright (c) Ippon
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestCommitTree(t *testing.T) {
	dir := gitRepo(t)

	tr, err := commitTree(dir, "main", fixtureScope())
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join("testdata", "base", "internal", "a", "a.go"))
	if err != nil {
		t.Fatal(err)
	}
	if got := string(tr["internal/a/a.go"]); got != string(want) {
		t.Errorf("internal/a/a.go at main:\n%s\nwant:\n%s", got, want)
	}

	// The head commit holds files the scope leaves out.
	tr, err = commitTree(dir, "HEAD", fixtureScope())
	if err != nil {
		t.Fatal(err)
	}
	for name := range tr {
		if !fixtureScope().includes(name) {
			t.Errorf("%s read from the commit, out of scope", name)
		}
	}
	if _, ok := tr["internal/a/b.go"]; !ok {
		t.Errorf("internal/a/b.go not read from the head commit: %v", tr)
	}

	// A directory the commit does not have: nothing to read, no error.
	tr, err = commitTree(dir, "main", scope{dir: "absent/", exclude: regexp.MustCompile(defaultExclude)})
	if err != nil || len(tr) != 0 {
		t.Errorf("absent directory: %d files, err = %v, want none", len(tr), err)
	}

	if _, err := commitTree(dir, "no-such-commit", fixtureScope()); err == nil || !strings.Contains(err.Error(), "git ls-tree") {
		t.Errorf("unknown commit: err = %v, want the git error", err)
	}
}

// The go command compiles a linked file, and a linked directory that is
// imported: a link in scope stops the run instead of hiding its functions.
// At the merge base it is left out, so that removing it passes.
func TestSymlinks(t *testing.T) {
	refused := map[string]string{
		"internal/a/link.go": "a.go",
		"internal/linked":    "a",
		"internal/outside":   "../cmd",
		// Go code two levels down the linked directory.
		"internal/deep": "../deep",
		// Two links in a row: stash holds only a link to a package.
		"internal/chained": "../stash",
		// A link to a Go file inside the linked directory.
		"internal/nestedfile": "../nested",
		// A package outside the repository, which cannot be inspected.
		"internal/escaping": "../../outside",
	}
	for link, target := range refused {
		t.Run(link, func(t *testing.T) {
			dir := gitRepo(t)
			writeFile(t, dir, "deep/x/y/z.go", "package y\n")
			writeFile(t, dir, "hidden/big.go", "package hidden\n")
			symlink(t, dir, "../hidden", "stash/inner")
			symlink(t, dir, "../hidden/big.go", "nested/linked.go")
			writeFile(t, filepath.Dir(dir), "outside/ext.go", "package outside\n")
			symlink(t, dir, target, link)
			_, err := dirTree(dir, fixtureScope())
			if err == nil || !strings.Contains(err.Error(), link+" is a symbolic link") {
				t.Fatalf("dirTree: err = %v, want the link refused", err)
			}
			var stdout, stderr strings.Builder
			if code := cli([]string{"-base", "HEAD", "-root", dir}, &stdout, &stderr); code != 2 || !strings.Contains(stderr.String(), link) {
				t.Errorf("exit code %d, want 2 naming the link\nstderr: %s", code, stderr.String())
			}

			runGit(t, dir, "add", "-A")
			runGit(t, dir, "commit", "-q", "-m", "link")
			tr, err := commitTree(dir, "HEAD", fixtureScope())
			if err != nil {
				t.Fatal(err)
			}
			for name := range tr {
				if strings.HasPrefix(name, link) {
					t.Errorf("commitTree read %s through a link", name)
				}
			}
		})
	}

	// Links the scope leaves out, as it leaves out a file or a directory of
	// that name: not Go, a test, a test-helper package, testdata, hidden. And
	// links to a directory that holds no Go file the scope would check: the go
	// command builds nothing through them.
	dir := gitRepo(t)
	writeFile(t, dir, "examples/agent/resource.tf", "# not Go\n")
	writeFile(t, dir, "examples/agent/sub/only_test.go", "package sub\n")
	writeFile(t, dir, "examples/agent/testdata/x.go", "package x\n")
	writeFile(t, dir, "examples/agent/_draft/x.go", "package x\n")
	// Links inside a linked directory that lead to no package: a file not
	// named like Go source, and nowhere.
	writeFile(t, dir, "examples/README.md", "# not Go\n")
	symlink(t, dir, "../README.md", "examples/agent/README.md")
	symlink(t, dir, "nowhere", "examples/agent/dangling")
	if err := os.Mkdir(filepath.Join(dir, "empty"), 0o750); err != nil {
		t.Fatal(err)
	}
	// Out of scope by its own name, whatever it leads to.
	writeFile(t, dir, "hidden/big.go", "package hidden\n")
	symlink(t, dir, "../hidden", "stash/inner")
	writeFile(t, filepath.Dir(dir), "outside/ext.go", "package outside\n")
	for link, target := range map[string]string{
		"internal/a/notes.txt":      "a.go",
		"internal/a/link_test.go":   "a_test.go",
		"internal/a/_link.go":       "a.go",
		"internal/sdktest/link.go":  "s.go",
		"internal/a/testdata/l.go":  "x.go",
		"internal/.hidden":          "a",
		"internal/a/dangling":       "nowhere",
		"internal/sdktest/linkedto": "../a",
		"internal/a/examples":       "../../examples/agent",
		"internal/emptydir":         "../empty",
		"internal/_chained":         "../stash",
		"internal/.escaping":        "../../outside",
		"internal/a/testdata/out":   "../../../../outside",
	} {
		symlink(t, dir, target, link)
	}
	want, err := dirTree(filepath.Join("testdata", "head"), fixtureScope())
	if err != nil {
		t.Fatal(err)
	}
	got, err := dirTree(dir, fixtureScope())
	if err != nil {
		t.Fatalf("links out of scope: %v", err)
	}
	if len(got) != len(want) {
		t.Errorf("read %d files with links out of scope, want %d", len(got), len(want))
	}
}

func symlink(t *testing.T, dir, target, link string) {
	t.Helper()
	path := filepath.Join(dir, filepath.FromSlash(link))
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, path); err != nil {
		t.Skipf("no symbolic links here: %v", err)
	}
}

func TestReadBatchObject(t *testing.T) {
	const object = "0123abcd"
	tests := map[string]struct {
		in      string
		want    string
		wantErr string
	}{
		"record":                {in: object + " blob 5\nhello\n", want: "hello"},
		"empty blob":            {in: object + " blob 0\n\n", want: ""},
		"content with newlines": {in: object + " blob 4\na\nb\n\nnext", want: "a\nb\n"},
		"no header":             {in: "", wantErr: "EOF"},
		"missing object":        {in: object + " missing\n", wantErr: "unexpected header"},
		"another object":        {in: "ffff blob 5\nhello\n", wantErr: "unexpected header"},
		"not a blob":            {in: object + " tree 5\nhello\n", wantErr: "unexpected header"},
		"size not a number":     {in: object + " blob five\nhello\n", wantErr: "invalid syntax"},
		"truncated content":     {in: object + " blob 5\nhel", wantErr: "EOF"},
		"no closing newline":    {in: object + " blob 5\nhelloX", wantErr: "not terminated by a newline"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := readBatchObject(bufio.NewReader(strings.NewReader(tc.in)), object)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("err = %v, want %q", err, tc.wantErr)
				}
				return
			}
			if err != nil || string(got) != tc.want {
				t.Errorf("got %q, err = %v, want %q", got, err, tc.want)
			}
		})
	}
}

func TestDirTreeErrors(t *testing.T) {
	if _, err := dirTree(filepath.Join(t.TempDir(), "absent"), fixtureScope()); err == nil {
		t.Error("no error for a root that does not exist")
	}
	// The root exists, the checked directory does not.
	if _, err := dirTree(t.TempDir(), fixtureScope()); err == nil {
		t.Error("no error for a root without the checked directory")
	}
}

func TestFindMergeBase(t *testing.T) {
	dir := gitRepo(t)
	main := runGit(t, dir, "rev-parse", "main")
	for _, base := range []string{"main", main, "HEAD~1"} {
		if got, err := findMergeBase(dir, base); err != nil || got != main {
			t.Errorf("findMergeBase(%q) = %q, %v, want %q", base, got, err, main)
		}
	}
	if _, err := findMergeBase(dir, "--all"); err == nil || !strings.Contains(err.Error(), "is not a revision") {
		t.Errorf("a base that reads as an option: err = %v", err)
	}
}

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	path := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}
