// Copyright (c) Ippon
// SPDX-License-Identifier: MPL-2.0

//go:build windows

package retry

import "os"

// openFlags opens a bundle file. Windows has no FIFO in the file system that
// a plain open would block on, and no O_NONBLOCK.
const openFlags = os.O_RDONLY

// isPlainFile reports whether a file of that mode may be uploaded. Go marks
// as irregular every reparse point that is not a symbolic link, which
// includes ordinary data files a sync client manages (OneDrive Files
// On-Demand placeholders) or Windows compresses; a plain open reads them, so
// they are accepted. A symbolic link, a directory, a pipe or a device is not.
// A junction carries no directory bit, but opening it yields a directory
// handle, which the check on the open handle refuses.
func isPlainFile(mode os.FileMode) bool {
	return mode.Type()&^os.ModeIrregular == 0
}
