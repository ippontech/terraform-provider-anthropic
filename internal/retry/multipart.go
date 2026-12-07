// Copyright (c) Ippon
// SPDX-License-Identifier: MPL-2.0

// Package retry provides retry helpers for operations that the Anthropic SDK
// cannot retry automatically.
//
// Multipart file uploads set req.Body without req.GetBody, so the SDK's
// built-in retry logic (which requires a replayable body) is bypassed for
// all 5xx responses. MultipartUpload works around this by re-opening files
// from disk on each attempt.
package retry

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
)

// NamedReader wraps an io.Reader with an explicit multipart filename.
//
// The SDK encoder picks a multipart filename from `Filename() string`,
// `Name() string` (path.Base'd), then the struct field name — in that
// order. We embed io.Reader (not *os.File) so the concrete file's
// Name() is not promoted; otherwise the SDK's path.Base fallback would
// flatten the bundle layout. The compile-time assertion below locks
// that contract.
type NamedReader struct {
	io.Reader
	name string
}

// NewNamedReader returns a NamedReader that reports filename as its multipart name.
func NewNamedReader(r io.Reader, filename string) NamedReader {
	return NamedReader{Reader: r, name: filename}
}

func (r NamedReader) Filename() string { return r.name }

var _ interface{ Filename() string } = NamedReader{}

// backoff returns the delay before the given retry attempt.
// Replaced by tests to avoid real sleeps.
var backoff = func(attempt int) time.Duration {
	return time.Duration(attempt) * 5 * time.Second
}

// MultipartUpload opens filePaths fresh on each attempt and calls fn with the
// resulting readers, retrying up to 3 times on 5xx API errors with backoff.
//
// Each file's multipart name is `dirName + "/" + <relPath>`, where relPath is
// the file's path relative to bundleRoot in forward-slash form, preserving
// nested subdirectories. dirName is the top-level directory name in the
// upload body and must match the `name` field of the bundle's SKILL.md
// frontmatter.
//
// Only regular files of bundleRoot are read: a symbolic link (at bundleRoot
// or a directory leading to it included), a path below a symlinked directory
// and a special file are errors, checked again on every attempt (openFiles).
//
// File-open errors and non-5xx API errors are returned immediately without
// retrying.
func MultipartUpload[T any](ctx context.Context, filePaths []string, bundleRoot, dirName string, fn func([]io.Reader) (T, error)) (T, error) {
	const maxAttempts = 3
	var zero T
	for attempt := 0; attempt < maxAttempts; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return zero, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}

		files, openedFiles, err := openFiles(filePaths, bundleRoot, dirName)
		if err != nil {
			return zero, err
		}

		result, err := fn(files)
		closeAll(openedFiles)
		if err == nil {
			return result, nil
		}

		var apierr *anthropic.Error
		if !errors.As(err, &apierr) || apierr.StatusCode < 500 || attempt == maxAttempts-1 {
			return zero, err
		}
	}
	return zero, nil // unreachable
}

// openFiles opens every listed file for one upload attempt.
//
// The lexical check (each path lies below bundleRoot) only says where a path
// claims to be. The files are therefore opened through an os.Root on
// bundleRoot, and each one must be a plain file reached through plain
// directories: a symbolic link, a path below a symlinked directory, and a
// special file (FIFO, device, socket) fail the upload before any request is
// sent, instead of sending the bytes of a file outside the bundle under an
// in-bundle name. bundleRoot itself must be a plain directory reached through
// plain directories too (openBundleRoot), since a link planted at or above a
// vendored skill's directory would otherwise be followed.
//
// Limit: a hard link is a regular file like any other, so a bundle that holds
// a hard link to a file outside it still uploads that file's bytes. Git does
// not carry hard links, and refusing every file with several links would
// refuse deduplicated checkouts.
//
// It runs on every attempt, so a file swapped between two attempts is checked
// again.
func openFiles(filePaths []string, bundleRoot, dirName string) ([]io.Reader, []*os.File, error) {
	rels := make([]string, 0, len(filePaths))
	for _, p := range filePaths {
		rel, err := filepath.Rel(bundleRoot, p)
		if err != nil {
			return nil, nil, fmt.Errorf("unable to compute path of %q relative to bundle root %q: %w", p, bundleRoot, err)
		}
		// IsLocal also returns true for ".", which means the file path equals
		// bundleRoot and is nonsensical as an upload — reject it explicitly.
		if rel == "." || !filepath.IsLocal(rel) {
			return nil, nil, fmt.Errorf("file %q is not inside bundle root %q (relative path: %q)", p, bundleRoot, rel)
		}
		rels = append(rels, rel)
	}

	root, err := openBundleRoot(bundleRoot)
	if err != nil {
		return nil, nil, err
	}
	// Files opened through the root stay valid after it is closed.
	defer func() { _ = root.Close() }()

	files := make([]io.Reader, 0, len(filePaths))
	opened := make([]*os.File, 0, len(filePaths))
	for i, rel := range rels {
		f, err := openBundleFile(root, rel, filePaths[i])
		if err != nil {
			closeAll(opened)
			return nil, nil, err
		}
		opened = append(opened, f)
		// The API requires forward slashes; normalise so Windows-built
		// binaries do not emit backslash names.
		uploadName := dirName + "/" + filepath.ToSlash(rel)
		files = append(files, NewNamedReader(f, uploadName))
	}
	return files, opened, nil
}

// openBundleRoot opens bundleRoot as an os.Root when it is a plain directory
// reached through plain directories.
//
// A vendored skill can plant a link at its own directory or at any directory
// above it inside the vendored tree (vendor/repo/skills -> /etc), and
// os.OpenRoot would follow it: every file of the directory it leads to would
// then pass the checks made below the root. The provider only sees paths, so
// it cannot tell where a vendored tree starts. It therefore refuses a link in
// every directory between the bundle and the deepest directory the bundle
// shares with the working directory (checkedSpan), which covers a bundle
// anywhere in the tree Terraform runs in. A Windows junction is refused like
// a link.
//
// The walk goes through an os.Root on that shared directory, so a directory
// swapped for a link while it runs cannot lead outside it, and the directory
// that is opened must be the one the walk saw.
func openBundleRoot(bundleRoot string) (*os.Root, error) {
	logicalCwd, resolvedCwd := workingDirectories()
	anchor, below := checkedSpan(logicalCwd, resolvedCwd, bundleRoot)
	if len(below) == 0 {
		root, err := os.OpenRoot(anchor)
		if err != nil {
			return nil, fmt.Errorf("unable to open bundle root %q: %w", bundleRoot, err)
		}
		return root, nil
	}

	from, err := os.OpenRoot(anchor)
	if err != nil {
		return nil, fmt.Errorf("unable to open bundle root %q: %w", bundleRoot, err)
	}
	defer func() { _ = from.Close() }()

	var listed os.FileInfo
	for i := range below {
		sub := filepath.Join(below[:i+1]...)
		info, err := from.Lstat(sub)
		if err != nil {
			return nil, fmt.Errorf("unable to open bundle root %q: %w", bundleRoot, err)
		}
		if !info.IsDir() {
			return nil, fmt.Errorf("bundle directory %q cannot be used: %q is a symbolic link or not a directory: %s; %s",
				bundleRoot, filepath.Join(anchor, sub), onlyPlainFiles, replaceLink)
		}
		listed = info
	}

	root, err := from.OpenRoot(filepath.Join(below...))
	if err != nil {
		return nil, fmt.Errorf("unable to open bundle root %q: %w", bundleRoot, err)
	}
	opened, err := root.Stat(".")
	if err != nil {
		_ = root.Close()
		return nil, fmt.Errorf("unable to open bundle root %q: %w", bundleRoot, err)
	}
	if !os.SameFile(listed, opened) {
		_ = root.Close()
		return nil, fmt.Errorf("bundle directory %q changed while it was being opened: %s", bundleRoot, onlyPlainFiles)
	}
	return root, nil
}

// workingDirectories returns the working directory as the process names it
// (logical: $PWD when it is valid, so it may go through the operator's own
// links) and with its links resolved (resolved: the form the kernel applies a
// relative path to). Either is "" when it cannot be read.
func workingDirectories() (logical, resolved string) {
	logical, err := os.Getwd()
	if err != nil {
		return "", ""
	}
	resolved, err = filepath.EvalSymlinks(logical)
	if err != nil {
		return logical, ""
	}
	return logical, resolved
}

// checkedSpan returns the directory the link check of a bundle directory
// starts from (anchor) and the directories to check below it, the last one
// being the bundle directory.
//
// The anchor is the deepest directory bundleRoot shares with the working
// directory: everything below it is checked, whether the bundle sits under
// the working directory (modules/x/skill) or beside it
// (../vendor/repo/skills/x). Directories above the anchor also lead to the
// working directory, so they are the operator's own layout (a symlinked home,
// /tmp on macOS) and may be links. A bundle that is the working directory, or
// one of its parents, has nothing to check.
//
// A relative bundleRoot is applied to resolvedCwd, as the kernel does. An
// absolute one keeps the spelling the configuration gave it, which is the
// logical one when it comes from abspath(path.module) or path.cwd in a
// project directory reached through a link: it is compared with both
// spellings of the working directory, and the one that shares the most with
// it wins, so that the operator's own link is not taken for a planted one.
// Both anchors are directories that lead to the working directory.
//
// When the bundle shares nothing but the volume root with the working
// directory, or the working directory is unknown, only the bundle directory
// itself is checked: its parents are then outside anything the provider can
// relate to the configuration.
func checkedSpan(logicalCwd, resolvedCwd, bundleRoot string) (anchor string, below []string) {
	if !filepath.IsAbs(bundleRoot) {
		if resolvedCwd == "" {
			return bundleDirectoryOnly(filepath.Clean(bundleRoot))
		}
		target := filepath.Join(resolvedCwd, bundleRoot)
		if anchor, below, ok := spanFrom(resolvedCwd, target); ok {
			return anchor, below
		}
		return bundleDirectoryOnly(target)
	}

	target := filepath.Clean(bundleRoot)
	found := false
	for _, cwd := range []string{logicalCwd, resolvedCwd} {
		a, b, ok := spanFrom(cwd, target)
		if ok && (!found || len(b) < len(below)) {
			anchor, below, found = a, b, true
		}
	}
	if !found {
		return bundleDirectoryOnly(target)
	}
	return anchor, below
}

// spanFrom is the span of target, a clean absolute path, seen from cwd: the
// deepest directory the two share and the directories below it down to
// target. ok is false when cwd is unknown, on another Windows volume, or
// shares nothing but the volume root with a target that is not below it.
func spanFrom(cwd, target string) (anchor string, below []string, ok bool) {
	if cwd == "" {
		return "", nil, false
	}
	rel, err := filepath.Rel(cwd, target)
	if err != nil {
		// Another Windows volume.
		return "", nil, false
	}
	if rel == "." {
		return target, nil, true
	}
	parts := strings.Split(rel, string(filepath.Separator))
	up := 0
	for up < len(parts) && parts[up] == ".." {
		up++
	}
	if up == len(parts) {
		return target, nil, true
	}
	anchor = cwd
	for range up {
		anchor = filepath.Dir(anchor)
	}
	// A working directory that is the volume root itself (up == 0) still
	// anchors the bundles below it: only a root reached by walking up means
	// the two share nothing.
	if up > 0 && filepath.Dir(anchor) == anchor {
		return "", nil, false
	}
	return anchor, parts[up:], true
}

// bundleDirectoryOnly is the span that checks target and nothing above it.
func bundleDirectoryOnly(target string) (anchor string, below []string) {
	if filepath.Dir(target) == target || target == "." {
		return target, nil
	}
	return filepath.Dir(target), []string{filepath.Base(target)}
}

// openBundleFile opens rel, a local path within root, when every directory on
// the way is a plain directory and the file is a plain file (isPlainFile).
// path is the configured path, for the error messages.
//
// Each component is checked with Lstat, which does not follow a link, then
// the handle that is opened must be the file the last Lstat saw
// (os.SameFile): a file swapped for a link or a special file between the
// check and the open is refused. The open does not block (openFlags), so a
// FIFO swapped in at that moment fails the type check instead of hanging the
// apply. A directory swapped for a link in that same window can at most
// redirect the open to another file of the bundle, since the root refuses
// any path that resolves outside it.
func openBundleFile(root *os.Root, rel, path string) (*os.File, error) {
	var listed os.FileInfo
	parts := strings.Split(rel, string(filepath.Separator))
	for i := range parts {
		sub := filepath.Join(parts[:i+1]...)
		info, err := root.Lstat(sub)
		if err != nil {
			return nil, fmt.Errorf("unable to open file %q: %w", path, err)
		}
		last := i == len(parts)-1
		switch {
		case info.Mode()&os.ModeSymlink != 0:
			if last {
				return nil, fmt.Errorf("file %q is a symbolic link: %s; %s", path, onlyPlainFiles, replaceLink)
			}
			return nil, fmt.Errorf("file %q lies below the symbolic link %q: %s; %s", path, sub, onlyPlainFiles, replaceLink)
		case last && !isPlainFile(info.Mode()):
			return nil, fmt.Errorf("file %q is not a regular file: %s", path, onlyPlainFiles)
		case !last && !info.IsDir():
			return nil, fmt.Errorf("unable to open file %q: %q is not a directory", path, sub)
		}
		listed = info
	}

	f, err := root.OpenFile(rel, openFlags, 0)
	if err != nil {
		return nil, fmt.Errorf("unable to open file %q: %w", path, err)
	}
	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("unable to open file %q: %w", path, err)
	}
	if !isPlainFile(info.Mode()) || !os.SameFile(info, listed) {
		_ = f.Close()
		return nil, fmt.Errorf("file %q is not a regular file, or changed while it was being opened: %s", path, onlyPlainFiles)
	}
	return f, nil
}

// onlyPlainFiles and replaceLink end the error of a path the upload refuses.
const (
	onlyPlainFiles = "a skill upload reads only regular files of a bundle directory, never symbolic links or special files"
	replaceLink    = "replace the link with a copy of its target"
)

func closeAll(files []*os.File) {
	for _, f := range files {
		_ = f.Close()
	}
}
