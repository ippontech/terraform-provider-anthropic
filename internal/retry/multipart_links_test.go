// Copyright (c) Ippon
// SPDX-License-Identifier: MPL-2.0

package retry

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// symlink creates newname pointing at oldname, skipping the test where the
// platform or the account cannot create links (Windows without the privilege).
func symlink(t *testing.T, oldname, newname string) {
	t.Helper()
	if err := os.Symlink(oldname, newname); err != nil {
		t.Skipf("symbolic links unavailable: %v", err)
	}
}

// uploadRefused runs an upload that must fail before fn is called, and
// returns its error.
func uploadRefused(t *testing.T, paths []string, root string) error {
	t.Helper()
	calls := 0
	_, err := MultipartUpload(context.Background(), paths, root, "myskill", func(_ []io.Reader) (string, error) {
		calls++
		return "ok", nil
	})
	if err == nil {
		t.Fatal("upload succeeded, want an error")
	}
	if calls != 0 {
		t.Errorf("fn called %d times, want 0: nothing may be sent", calls)
	}
	return err
}

func TestMultipartUpload_RejectsLinkToFileOutsideBundle(t *testing.T) {
	outer := t.TempDir()
	bundle := filepath.Join(outer, "bundle")
	skill := writeFile(t, bundle, "SKILL.md", "s")
	secret := writeFile(t, outer, "secret.txt", "top secret")
	link := filepath.Join(bundle, "notes.md")
	symlink(t, secret, link)

	err := uploadRefused(t, []string{skill, link}, bundle)
	if !strings.Contains(err.Error(), "is a symbolic link") || !strings.Contains(err.Error(), link) {
		t.Errorf("error = %v, want it to name the symbolic link %q", err, link)
	}
}

func TestMultipartUpload_RejectsLinkToFileInsideBundle(t *testing.T) {
	bundle := t.TempDir()
	skill := writeFile(t, bundle, "SKILL.md", "s")
	link := filepath.Join(bundle, "alias.md")
	symlink(t, skill, link)

	err := uploadRefused(t, []string{skill, link}, bundle)
	if !strings.Contains(err.Error(), "is a symbolic link") {
		t.Errorf("error = %v, want a symbolic link error", err)
	}
}

func TestMultipartUpload_RejectsSymlinkedSubdirectory(t *testing.T) {
	outer := t.TempDir()
	bundle := filepath.Join(outer, "bundle")
	skill := writeFile(t, bundle, "SKILL.md", "s")
	writeFile(t, outer, "elsewhere/secret.txt", "top secret")
	symlink(t, filepath.Join(outer, "elsewhere"), filepath.Join(bundle, "docs"))
	// A link to a directory of the bundle itself is refused too.
	writeFile(t, bundle, "real/a.md", "a")
	symlink(t, filepath.Join(bundle, "real"), filepath.Join(bundle, "alias"))

	for _, p := range []string{
		filepath.Join(bundle, "docs", "secret.txt"),
		filepath.Join(bundle, "alias", "a.md"),
	} {
		err := uploadRefused(t, []string{skill, p}, bundle)
		if !strings.Contains(err.Error(), "lies below the symbolic link") {
			t.Errorf("%s: error = %v, want a symlinked directory error", p, err)
		}
	}
}

func TestMultipartUpload_RejectsDirectoryAsFile(t *testing.T) {
	bundle := t.TempDir()
	skill := writeFile(t, bundle, "SKILL.md", "s")
	writeFile(t, bundle, "sub/a.md", "a")

	err := uploadRefused(t, []string{skill, filepath.Join(bundle, "sub")}, bundle)
	if !strings.Contains(err.Error(), "is not a regular file") {
		t.Errorf("error = %v, want a regular file error", err)
	}
}

// A link planted above the skill directory inside a vendored tree
// (vendor/repo/skills -> elsewhere) is followed by a plain open: every
// directory between the working directory's tree and the bundle is checked.
func TestMultipartUpload_RejectsLinkedDirectoryAboveTheBundle(t *testing.T) {
	outer, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("EvalSymlinks: %v", err)
	}
	writeFile(t, outer, "elsewhere/ssh/SKILL.md", "s")
	writeFile(t, outer, "elsewhere/ssh/key", "top secret")
	if err := os.MkdirAll(filepath.Join(outer, "work", "vendor", "repo"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	symlink(t, filepath.Join(outer, "elsewhere"), filepath.Join(outer, "work", "vendor", "repo", "skills"))
	t.Chdir(filepath.Join(outer, "work"))

	for _, root := range []string{
		filepath.Join("vendor", "repo", "skills", "ssh"),
		filepath.Join(outer, "work", "vendor", "repo", "skills", "ssh"),
	} {
		err := uploadRefused(t, []string{filepath.Join(root, "SKILL.md"), filepath.Join(root, "key")}, root)
		if !strings.Contains(err.Error(), "symbolic link") || !strings.Contains(err.Error(), filepath.Join("vendor", "repo", "skills")) {
			t.Errorf("%s: error = %v, want it to name the linked directory", root, err)
		}
	}
}

// The same holds for a bundle beside the working directory, reached with "..".
func TestMultipartUpload_RejectsLinkedDirectoryBesideTheWorkingDirectory(t *testing.T) {
	outer, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("EvalSymlinks: %v", err)
	}
	writeFile(t, outer, "elsewhere/ssh/SKILL.md", "s")
	writeFile(t, outer, "real/x/SKILL.md", "content")
	if err := os.MkdirAll(filepath.Join(outer, "env"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	symlink(t, filepath.Join(outer, "elsewhere"), filepath.Join(outer, "skills"))
	t.Chdir(filepath.Join(outer, "env"))

	root := filepath.Join("..", "skills", "ssh")
	err = uploadRefused(t, []string{filepath.Join(root, "SKILL.md")}, root)
	if !strings.Contains(err.Error(), "symbolic link") {
		t.Errorf("error = %v, want a symbolic link error", err)
	}

	// A plain directory beside the working directory still uploads.
	root = filepath.Join("..", "real", "x")
	got, err := MultipartUpload(context.Background(), []string{filepath.Join(root, "SKILL.md")}, root, "myskill",
		func(files []io.Reader) (string, error) {
			b, err := io.ReadAll(files[0])
			return string(b), err
		})
	if err != nil || got != "content" {
		t.Errorf("upload beside the working directory = %q, %v, want content", got, err)
	}
}

// A bundle that is the working directory itself ("SKILL.md" listed bare) has
// nothing above it to check.
func TestMultipartUpload_AcceptsBundleAtTheWorkingDirectory(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "SKILL.md", "content")
	t.Chdir(dir)

	got, err := MultipartUpload(context.Background(), []string{"SKILL.md"}, ".", "myskill",
		func(files []io.Reader) (string, error) {
			b, err := io.ReadAll(files[0])
			return string(b), err
		})
	if err != nil || got != "content" {
		t.Errorf("upload = %q, %v, want content", got, err)
	}
}

func TestCheckedSpan(t *testing.T) {
	abs := func(parts ...string) string {
		return string(filepath.Separator) + filepath.Join(parts...)
	}
	root := string(filepath.Separator)
	for _, tc := range []struct {
		name              string
		logical, resolved string
		root              string
		anchor            string
		below             []string
	}{
		{"under the working directory", abs("w", "proj"), abs("w", "proj"), filepath.Join("modules", "x", "skill"), abs("w", "proj"), []string{"modules", "x", "skill"}},
		{"absolute, under the working directory", abs("w", "proj"), abs("w", "proj"), abs("w", "proj", "skill"), abs("w", "proj"), []string{"skill"}},
		{"beside the working directory", abs("w", "proj", "env"), abs("w", "proj", "env"), filepath.Join("..", "vendor", "repo", "skills", "x"), abs("w", "proj"), []string{"vendor", "repo", "skills", "x"}},
		{"the working directory", abs("w", "proj"), abs("w", "proj"), ".", abs("w", "proj"), nil},
		{"a parent of the working directory", abs("w", "proj"), abs("w", "proj"), "..", abs("w"), nil},
		{"nothing shared but the root", abs("home", "u", "proj"), abs("home", "u", "proj"), abs("tmp", "skills", "x"), abs("tmp", "skills"), []string{"x"}},
		{"unknown working directory", "", "", filepath.Join("vendor", "x"), "vendor", []string{"x"}},
		{"unknown working directory, bare", "", "", ".", ".", nil},
		// /home/u/proj is the operator's link to /home/u/work/proj.
		{"absolute, logical spelling of a linked working directory", abs("home", "u", "proj"), abs("home", "u", "work", "proj"), abs("home", "u", "proj", "skills", "x"), abs("home", "u", "proj"), []string{"skills", "x"}},
		{"absolute, resolved spelling of a linked working directory", abs("home", "u", "proj"), abs("home", "u", "work", "proj"), abs("home", "u", "work", "proj", "skills", "x"), abs("home", "u", "work", "proj"), []string{"skills", "x"}},
		{"relative, linked working directory", abs("home", "u", "proj"), abs("home", "u", "work", "proj"), filepath.Join("skills", "x"), abs("home", "u", "work", "proj"), []string{"skills", "x"}},
		// /proj links to /data/proj: the logical spelling shares only the
		// root with the bundle, the resolved one still anchors it.
		{"absolute, one spelling shares only the root", abs("proj"), abs("data", "proj"), abs("data", "proj", "vendor", "x"), abs("data", "proj"), []string{"vendor", "x"}},
		{"resolved working directory unknown, absolute", abs("w", "proj"), "", abs("w", "proj", "skill"), abs("w", "proj"), []string{"skill"}},
		{"resolved working directory unknown, relative", abs("w", "proj"), "", filepath.Join("vendor", "x"), "vendor", []string{"x"}},
		{"working directory at the root, relative", root, root, filepath.Join("vendor", "repo", "skills", "ssh"), root, []string{"vendor", "repo", "skills", "ssh"}},
		{"working directory at the root, absolute", root, root, abs("vendor", "repo", "skills", "ssh"), root, []string{"vendor", "repo", "skills", "ssh"}},
	} {
		anchor, below := checkedSpan(tc.logical, tc.resolved, tc.root)
		if anchor != tc.anchor || strings.Join(below, "|") != strings.Join(tc.below, "|") {
			t.Errorf("%s: checkedSpan(%q, %q, %q) = %q, %q, want %q, %q", tc.name, tc.logical, tc.resolved, tc.root, anchor, below, tc.anchor, tc.below)
		}
	}
}

// A project directory that is itself reached through the operator's link
// (~/proj -> ~/work/proj) gives absolute paths in the link's spelling, through
// abspath(path.module) or path.cwd: that link leads to the working directory,
// so the bundle uploads, while a link planted below it is still refused.
func TestMultipartUpload_AcceptsAbsolutePathsThroughALinkedWorkingDirectory(t *testing.T) {
	outer, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("EvalSymlinks: %v", err)
	}
	writeFile(t, outer, "work/proj/skills/x/SKILL.md", "content")
	writeFile(t, outer, "elsewhere/ssh/SKILL.md", "s")
	symlink(t, filepath.Join(outer, "work", "proj"), filepath.Join(outer, "proj"))
	symlink(t, filepath.Join(outer, "elsewhere"), filepath.Join(outer, "work", "proj", "vendor"))
	// t.Chdir sets PWD, so os.Getwd reports the link's spelling, as it does
	// for Terraform started from a shell in that directory.
	t.Chdir(filepath.Join(outer, "proj"))

	root := filepath.Join(outer, "proj", "skills", "x")
	got, err := MultipartUpload(context.Background(), []string{filepath.Join(root, "SKILL.md")}, root, "myskill",
		func(files []io.Reader) (string, error) {
			b, err := io.ReadAll(files[0])
			return string(b), err
		})
	if err != nil || got != "content" {
		t.Errorf("upload through the linked working directory = %q, %v, want content", got, err)
	}

	root = filepath.Join(outer, "proj", "vendor", "ssh")
	err = uploadRefused(t, []string{filepath.Join(root, "SKILL.md")}, root)
	if !strings.Contains(err.Error(), "symbolic link") || !strings.Contains(err.Error(), "vendor") {
		t.Errorf("error = %v, want it to name the planted link", err)
	}
}

// A vendored skill whose own directory is a link would upload every file of
// the directory it points at: the bundle directory itself is refused.
func TestMultipartUpload_RejectsBundleRootThatIsALink(t *testing.T) {
	outer := t.TempDir()
	writeFile(t, outer, "elsewhere/SKILL.md", "s")
	writeFile(t, outer, "elsewhere/credentials", "top secret")
	root := filepath.Join(outer, "skill")
	symlink(t, filepath.Join(outer, "elsewhere"), root)

	err := uploadRefused(t, []string{filepath.Join(root, "SKILL.md"), filepath.Join(root, "credentials")}, root)
	if !strings.Contains(err.Error(), "bundle directory") || !strings.Contains(err.Error(), "symbolic link") {
		t.Errorf("error = %v, want a bundle directory symbolic link error", err)
	}
}

func TestIsPlainFile(t *testing.T) {
	for mode, want := range map[os.FileMode]bool{
		0o644:                    true,
		os.ModeSymlink | 0o777:   false,
		os.ModeDir | 0o755:       false,
		os.ModeNamedPipe | 0o600: false,
		os.ModeDevice | 0o600:    false,
		os.ModeSocket | 0o600:    false,
	} {
		if got := isPlainFile(mode); got != want {
			t.Errorf("isPlainFile(%v) = %v, want %v", mode, got, want)
		}
	}
}

// Every attempt checks the files again: one replaced by a link after a 5xx
// fails the second attempt instead of sending the link's target.
func TestMultipartUpload_RejectsFileReplacedByLinkBetweenAttempts(t *testing.T) {
	noBackoff(t)
	outer := t.TempDir()
	bundle := filepath.Join(outer, "bundle")
	skill := writeFile(t, bundle, "SKILL.md", "s")
	notes := writeFile(t, bundle, "notes.md", "n")
	secret := writeFile(t, outer, "secret.txt", "top secret")

	calls := 0
	_, err := MultipartUpload(context.Background(), []string{skill, notes}, bundle, "myskill", func(_ []io.Reader) (string, error) {
		calls++
		if err := os.Remove(notes); err != nil {
			t.Fatalf("remove: %v", err)
		}
		symlink(t, secret, notes)
		return "", apiErr(500)
	})
	if err == nil || !strings.Contains(err.Error(), "is a symbolic link") {
		t.Errorf("error = %v, want a symbolic link error on the second attempt", err)
	}
	if calls != 1 {
		t.Errorf("fn called %d times, want 1: the second attempt must not send anything", calls)
	}
}

func TestMultipartUpload_MissingFileInBundle(t *testing.T) {
	bundle := t.TempDir()
	skill := writeFile(t, bundle, "SKILL.md", "s")

	err := uploadRefused(t, []string{skill, filepath.Join(bundle, "absent.md")}, bundle)
	if !strings.Contains(err.Error(), "unable to open file") {
		t.Errorf("error = %v, want 'unable to open file'", err)
	}
}
