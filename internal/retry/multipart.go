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
// Only regular files inside bundleRoot are read: a symbolic link, a path
// below a symlinked directory and a special file are errors, checked again
// on every attempt (openFiles).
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
// bundleRoot, and each one must be a regular file reached through plain
// directories: a symbolic link, a path below a symlinked directory, and a
// special file (FIFO, device, socket) fail the upload before any request is
// sent, instead of sending the bytes of a file outside the bundle under an
// in-bundle name. bundleRoot itself may be reached through a link (os.OpenRoot
// resolves it once); nothing below it may be one.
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

	root, err := os.OpenRoot(bundleRoot)
	if err != nil {
		return nil, nil, fmt.Errorf("unable to open bundle root %q: %w", bundleRoot, err)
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

// openBundleFile opens rel, a local path within root, when every directory on
// the way is a plain directory and the file is a regular file. path is the
// configured path, for the error messages.
//
// Each component is checked with Lstat, which does not follow a link, then
// the handle that is opened must be the regular file the last Lstat saw
// (os.SameFile): a file swapped for a link or a special file between the
// check and the open is refused. The open does not block (openFlags), so a
// FIFO swapped in at that moment fails the type check instead of hanging the
// apply. A directory swapped for a link in that same window can at most
// redirect the open to another regular file of the bundle, since the root
// refuses any path that resolves outside it.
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
				return nil, fmt.Errorf("file %q is a symbolic link: %s", path, onlyRegularFiles)
			}
			return nil, fmt.Errorf("file %q lies below the symbolic link %q: %s", path, sub, onlyRegularFiles)
		case last && !info.Mode().IsRegular():
			return nil, fmt.Errorf("file %q is not a regular file: %s", path, onlyRegularFiles)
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
	if !info.Mode().IsRegular() || !os.SameFile(info, listed) {
		_ = f.Close()
		return nil, fmt.Errorf("file %q is not a regular file, or changed while it was being opened: %s", path, onlyRegularFiles)
	}
	return f, nil
}

// onlyRegularFiles ends the error of a file the upload refuses.
const onlyRegularFiles = "a skill upload reads only regular files inside the bundle directory, " +
	"never symbolic links or special files; replace the link with a copy of its target"

func closeAll(files []*os.File) {
	for _, f := range files {
		_ = f.Close()
	}
}
