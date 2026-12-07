// Copyright (c) Ippon
// SPDX-License-Identifier: MPL-2.0

//go:build windows

package retry

import (
	"os"
	"testing"
)

// Go reports a non-link reparse point (a OneDrive placeholder, a compressed
// file) as irregular: it is a data file a plain open reads, and stays
// uploadable.
func TestIsPlainFile_AcceptsIrregularDataFiles(t *testing.T) {
	if !isPlainFile(os.ModeIrregular | 0o666) {
		t.Error("isPlainFile refused an irregular data file")
	}
	if isPlainFile(os.ModeIrregular | os.ModeSymlink | 0o666) {
		t.Error("isPlainFile accepted a symbolic link")
	}
}
