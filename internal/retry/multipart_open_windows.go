// Copyright (c) Ippon
// SPDX-License-Identifier: MPL-2.0

//go:build windows

package retry

import "os"

// openFlags opens a bundle file. Windows has no FIFO in the file system that
// a plain open would block on, and no O_NONBLOCK.
const openFlags = os.O_RDONLY
