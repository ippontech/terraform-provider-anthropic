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

// Directories above the bundle may be links (a symlinked module directory,
// /tmp on macOS): only the bundle directory and what lies below it are checked.
func TestMultipartUpload_AcceptsBundleBelowALinkedAncestor(t *testing.T) {
	outer := t.TempDir()
	writeFile(t, outer, "real/bundle/SKILL.md", "content")
	writeFile(t, outer, "real/bundle/sub/a.md", "a")
	symlink(t, filepath.Join(outer, "real"), filepath.Join(outer, "linked"))
	root := filepath.Join(outer, "linked", "bundle")

	var got []string
	_, err := MultipartUpload(context.Background(),
		[]string{filepath.Join(root, "SKILL.md"), filepath.Join(root, "sub", "a.md")}, root, "myskill",
		func(files []io.Reader) (string, error) {
			for _, f := range files {
				b, err := io.ReadAll(f)
				if err != nil {
					return "", err
				}
				got = append(got, string(b))
			}
			return "ok", nil
		})
	if err != nil {
		t.Fatalf("MultipartUpload: %v", err)
	}
	if len(got) != 2 || got[0] != "content" || got[1] != "a" {
		t.Errorf("contents = %q, want [content a]", got)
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
