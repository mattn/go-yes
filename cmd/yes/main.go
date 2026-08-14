package main

import (
	"os"
	"strings"
)

func main() {
	line := "y\n"
	if len(os.Args) > 1 {
		line = strings.Join(os.Args[1:], " ") + "\n"
	}

	// Fill a block with whole copies of the line so every syscall stays
	// line-aligned.
	copysize := len(line)
	bufsiz := defaultBufSize
	if copysize > bufsiz {
		bufsiz = copysize
	}
	buf := alloc(bufsiz / copysize * copysize)
	for off := 0; off < len(buf); off += copysize {
		copy(buf[off:], line)
	}

	run(buf, copysize)
}

func writeLoop(buf []byte) {
	for {
		rem := buf
		for len(rem) > 0 {
			n, err := os.Stdout.Write(rem)
			if err != nil {
				return
			}
			rem = rem[n:]
		}
	}
}
