//go:build !linux && !windows

package main

const defaultBufSize = 64 * 1024

func alloc(n int) []byte { return make([]byte, n) }

func run(buf []byte, copysize int) { writeLoop(buf) }
