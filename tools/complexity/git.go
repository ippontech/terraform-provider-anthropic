// Copyright (c) Ippon
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// git runs git in dir ("" for the current directory) and returns its
// standard output.
func git(dir string, args ...string) ([]byte, error) {
	return gitInput(dir, nil, args...)
}

func gitInput(dir string, stdin io.Reader, args ...string) ([]byte, error) {
	//nolint:gosec // G204: always git; findMergeBase refuses a -base that git would read as an option.
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Stdin = stdin
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

// findMergeBase returns the merge base of HEAD and base, a full commit hash.
func findMergeBase(root, base string) (string, error) {
	if strings.HasPrefix(base, "-") {
		return "", fmt.Errorf("-base %q is not a revision", base)
	}
	out, err := git(root, "merge-base", base, "HEAD")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// commitTree reads the files of a commit that the scope includes, with one
// git cat-file process for all of them.
func commitTree(root, commit string, sc scope) (tree, error) {
	out, err := git(root, "ls-tree", "-r", "-z", "--full-tree", commit, "--", sc.dir)
	if err != nil {
		return nil, err
	}
	var names, objects []string
	for entry := range strings.SplitSeq(strings.TrimSuffix(string(out), "\x00"), "\x00") {
		if entry == "" {
			continue
		}
		// <mode> SP <type> SP <object> TAB <path>
		meta, name, ok := strings.Cut(entry, "\t")
		fields := strings.Fields(meta)
		if !ok || len(fields) != 3 {
			return nil, fmt.Errorf("git ls-tree: unexpected entry %q", entry)
		}
		// Regular files only: no submodule, and no symbolic link (120000),
		// which dirTree refuses in the working tree, so a link at the merge
		// base only has to go.
		if (fields[0] != "100644" && fields[0] != "100755") || !sc.includes(name) {
			continue
		}
		names = append(names, name)
		objects = append(objects, fields[2])
	}
	t := tree{}
	if len(names) == 0 {
		return t, nil
	}
	out, err = gitInput(root, strings.NewReader(strings.Join(objects, "\n")+"\n"), "cat-file", "--batch")
	if err != nil {
		return nil, err
	}
	r := bufio.NewReader(bytes.NewReader(out))
	for i, name := range names {
		content, err := readBatchObject(r, objects[i])
		if err != nil {
			return nil, fmt.Errorf("git cat-file %s (%s): %w", objects[i], name, err)
		}
		t[name] = content
	}
	return t, nil
}

// readBatchObject reads one "<object> <type> <size>\n<content>\n" record of
// git cat-file --batch.
func readBatchObject(r *bufio.Reader, object string) ([]byte, error) {
	header, err := r.ReadString('\n')
	if err != nil {
		return nil, err
	}
	fields := strings.Fields(header)
	if len(fields) != 3 || fields[0] != object || fields[1] != "blob" {
		return nil, fmt.Errorf("unexpected header %q", strings.TrimSpace(header))
	}
	size, err := strconv.Atoi(fields[2])
	if err != nil {
		return nil, err
	}
	content := make([]byte, size+1)
	if _, err := io.ReadFull(r, content); err != nil {
		return nil, err
	}
	if content[size] != '\n' {
		return nil, errors.New("record not terminated by a newline")
	}
	return content[:size], nil
}

// dirTree reads the files of the working tree that the scope includes,
// through an os.Root so that no symbolic link leads out of the repository.
//
// A symbolic link in scope is an error rather than a file left out: the go
// command compiles a linked file, and a linked directory that is imported, so
// skipping the link would take its functions out of the ratchet, and following
// it would score them under a path the merge base does not have.
func dirTree(root string, sc scope) (tree, error) {
	r, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	defer func() { _ = r.Close() }()
	fsys := r.FS()
	t := tree{}
	start := strings.TrimSuffix(sc.dir, "/")
	err = fs.WalkDir(fsys, start, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if name != start && (d.Name() == "testdata" || strings.HasPrefix(d.Name(), ".") || strings.HasPrefix(d.Name(), "_")) {
				return fs.SkipDir
			}
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 && sc.includesLink(root, fsys, name) {
			return fmt.Errorf("%s is a symbolic link: the ratchet does not score through links, commit the file or the directory itself", name)
		}
		if !d.Type().IsRegular() || !sc.includes(name) {
			return nil
		}
		content, err := fs.ReadFile(fsys, name)
		if err != nil {
			return err
		}
		t[name] = content
		return nil
	})
	return t, err
}

// includesLink reports whether a symbolic link stands where the scope checks
// code: it is named like a file the scope includes, or leads to a directory
// that holds such a file under the link's path, at any depth. A link to a
// directory without Go code (fixtures, examples) hides no function.
//
// What cannot be inspected counts as code: a link to a directory inside that
// directory, which the go command would follow in turn, and a directory that
// cannot be read through the repository root, because the link leaves it. A
// link found there that leads to a file not named like Go source, or nowhere,
// hides nothing.
func (s scope) includesLink(root string, fsys fs.FS, name string) bool {
	if s.includes(name) {
		return true
	}
	// Through the operating system, as the go command reads it: a link that
	// leads nowhere, or to a file not named like Go source, hides nothing.
	if !leadsToDir(root, name) {
		return false
	}
	// A Go file placed right under p would be in scope.
	holdsScope := func(p string) bool { return s.includes(p + "/x.go") }
	found := false
	_ = fs.WalkDir(fsys, name, func(p string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			found = holdsScope(p)
		case d.IsDir():
			return nil
		case d.Type()&fs.ModeSymlink != 0:
			found = s.includes(p) || (holdsScope(p) && leadsToDir(root, p))
		default:
			found = s.includes(p)
		}
		if found {
			return fs.SkipAll
		}
		if err != nil {
			return fs.SkipDir
		}
		return nil
	})
	return found
}

// leadsToDir reports whether a slash-separated path of the repository is a
// directory once its symbolic links are resolved.
func leadsToDir(root, name string) bool {
	info, err := os.Stat(filepath.Join(root, filepath.FromSlash(name)))
	return err == nil && info.IsDir()
}
