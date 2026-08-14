//go:build linux

package main

import (
	"syscall"
	"unsafe"
)

const fSetPipeSz = 1031 // F_SETPIPE_SZ

const defaultBufSize = 64 * 1024

// alloc returns page-aligned memory outside the Go heap, as vmsplice below
// wants.
func alloc(n int) []byte {
	buf, err := syscall.Mmap(-1, 0, n,
		syscall.PROT_READ|syscall.PROT_WRITE,
		syscall.MAP_PRIVATE|syscall.MAP_ANONYMOUS)
	if err != nil {
		return make([]byte, n)
	}
	return buf
}

func run(buf []byte, copysize int) {
	// A larger pipe buffer reduces reader/writer lockstep; best effort.
	syscall.Syscall(syscall.SYS_FCNTL, 1, fSetPipeSz, 1024*1024)

	// Zero-copy path: vmsplice maps the pages of our immutable buffer into
	// the pipe instead of copying them. The pages must never be modified
	// afterwards, which holds here. Falls back to plain write(2) when
	// stdout is not a pipe (or vmsplice is unavailable).
	// Short splices are frequent when the pipe is nearly full, and
	// resplicing an unaligned tail is ~2x slower than starting over from
	// the page-aligned buffer start. So when a cut lands on a line
	// boundary, restart; otherwise splice just enough to finish the torn
	// line first.
	var iov syscall.Iovec
	for {
		pos, size := 0, len(buf)
		for {
			iov.Base = &buf[pos]
			iov.SetLen(size)
			n, _, errno := syscall.Syscall6(syscall.SYS_VMSPLICE, 1,
				uintptr(unsafe.Pointer(&iov)), 1, 0, 0, 0)
			switch errno {
			case 0:
			case syscall.EINTR:
				continue
			case syscall.EPIPE:
				// Exit quietly when the reader is gone, like GNU yes.
				return
			default:
				writeLoop(buf)
				return
			}
			end := pos + int(n)
			frac := end % copysize
			if frac == 0 {
				break
			}
			pos = end
			size = copysize - frac
		}
	}
}
