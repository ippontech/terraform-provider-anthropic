// Copyright (c) Ippon
// SPDX-License-Identifier: MPL-2.0

//go:build !windows

package retry

import (
	"os"
	"syscall"
)

// openFlags opens a bundle file without blocking: a FIFO swapped in after the
// type check would otherwise block the open forever, before the check on the
// open handle that refuses it. O_NONBLOCK has no effect on a regular file.
const openFlags = os.O_RDONLY | syscall.O_NONBLOCK

// isPlainFile reports whether a file of that mode may be uploaded: a regular
// file.
func isPlainFile(mode os.FileMode) bool {
	return mode.IsRegular()
}
