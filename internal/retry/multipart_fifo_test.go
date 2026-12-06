// Copyright (c) Ippon
// SPDX-License-Identifier: MPL-2.0

//go:build !windows

package retry

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// unblockFIFO opens the write end of a FIFO so that a reader stuck on its
// open returns and the test binary can exit.
func unblockFIFO(path string) {
	if w, err := os.OpenFile(path, os.O_WRONLY|syscall.O_NONBLOCK, 0); err == nil {
		_ = w.Close()
	}
}

// A plain open of a FIFO blocks until a writer shows up, with the state lock
// held. A listed FIFO is refused on its type, without being opened.
func TestMultipartUpload_RejectsFIFO(t *testing.T) {
	bundle := t.TempDir()
	skill := writeFile(t, bundle, "SKILL.md", "s")
	fifo := filepath.Join(bundle, "pipe.md")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Skipf("mkfifo unavailable: %v", err)
	}

	done := make(chan error, 1)
	go func() {
		_, opened, err := openFiles([]string{skill, fifo}, bundle, "myskill")
		closeAll(opened)
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "is not a regular file") {
			t.Errorf("error = %v, want a regular file error", err)
		}
	case <-time.After(10 * time.Second):
		unblockFIFO(fifo)
		t.Fatal("openFiles blocked on a FIFO")
	}
}

// The open itself does not block either, for a FIFO swapped in between the
// type check and the open: the check on the open handle then refuses it.
func TestOpenFlagsDoNotBlockOnAFIFO(t *testing.T) {
	bundle := t.TempDir()
	fifo := filepath.Join(bundle, "pipe.md")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Skipf("mkfifo unavailable: %v", err)
	}
	root, err := os.OpenRoot(bundle)
	if err != nil {
		t.Fatalf("OpenRoot: %v", err)
	}
	defer func() { _ = root.Close() }()

	done := make(chan error, 1)
	go func() {
		f, err := root.OpenFile("pipe.md", openFlags, 0)
		if err == nil {
			_ = f.Close()
		}
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("non-blocking open of a FIFO: %v", err)
		}
	case <-time.After(10 * time.Second):
		unblockFIFO(fifo)
		t.Fatal("the open blocked on a FIFO")
	}
}
