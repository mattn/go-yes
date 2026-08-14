//go:build windows

package main

// Windows has no vmsplice(2) equivalent: WriteFileGather needs unbuffered file
// handles, TransmitFile is sockets only, and the pipe stdout inherited from the
// shell is opened without FILE_FLAG_OVERLAPPED. Cutting the number of writes is
// the only lever left, and 256 KiB measured fastest -- larger blocks fall back
// to roughly the 64 KiB rate once they stop fitting in L2.
const defaultBufSize = 256 * 1024

func alloc(n int) []byte { return make([]byte, n) }

func run(buf []byte, copysize int) { writeLoop(buf) }
