// Copyright (c) Ippon
// SPDX-License-Identifier: MPL-2.0

//go:build !windows

package plugins

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// A listed file swapped for a FIFO would block a plain open forever, before
// the check that refuses it, with the state lock held. The open does not
// block, so the read fails at once.
func TestPluginSource_refusesAFileSwappedForAFIFO(t *testing.T) {
	t.Parallel()
	root := writePluginDir(t)
	src, err := listPluginSource(root, "")
	if err != nil {
		t.Fatalf("listPluginSource: %v", err)
	}
	target := filepath.Join(root, "skills", "account-research", "SKILL.md")
	mustRemove(t, target)
	if err := syscall.Mkfifo(target, 0o600); err != nil {
		t.Skipf("mkfifo unavailable: %v", err)
	}

	done := make(chan error, 1)
	go func() {
		_, err := src.hash()
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil {
			t.Error("hash succeeded on a FIFO")
		}
	case <-time.After(10 * time.Second):
		// Unblock the stuck open so the test binary can exit.
		if w, err := os.OpenFile(target, os.O_WRONLY|syscall.O_NONBLOCK, 0); err == nil {
			_ = w.Close()
		}
		t.Fatal("hash blocked on a FIFO")
	}
}

// A listed subdirectory swapped for a FIFO, or for a link to one, would block
// the open of that directory the same way: Root.OpenRoot takes no flags. The
// walk opens it as a directory only, so the listing fails at once.
func TestWalkPluginDir_refusesADirectorySwappedForAFIFO(t *testing.T) {
	t.Parallel()
	for name, viaLink := range map[string]bool{"a FIFO": false, "a link to a FIFO": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			root := writePluginDir(t)
			skills := filepath.Join(root, "skills")
			sub := filepath.Join(skills, "account-research")

			parent, err := os.OpenRoot(skills)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = parent.Close() }()
			listed, err := parent.Lstat("account-research")
			if err != nil {
				t.Fatal(err)
			}
			if err := os.RemoveAll(sub); err != nil {
				t.Fatal(err)
			}
			fifo := sub
			if viaLink {
				fifo = filepath.Join(skills, "pipe")
				mustSymlink(t, "pipe", sub)
			}
			if err := syscall.Mkfifo(fifo, 0o600); err != nil {
				t.Skipf("mkfifo unavailable: %v", err)
			}

			var files []pluginSourceFile
			done := make(chan error, 1)
			go func() {
				done <- walkListedDir(parent, root, "skills/account-research", "account-research", listed, &files)
			}()
			select {
			case err := <-done:
				if err == nil {
					t.Error("the walk succeeded on a FIFO")
				}
				if len(files) != 0 {
					t.Errorf("files = %+v, want none", files)
				}
			case <-time.After(10 * time.Second):
				// Unblock the stuck open so the test binary can exit.
				if w, err := os.OpenFile(fifo, os.O_WRONLY|syscall.O_NONBLOCK, 0); err == nil {
					_ = w.Close()
				}
				t.Fatal("the walk blocked on a FIFO")
			}
		})
	}
}
