//go:build !linux

package main

func alloc(n int) []byte { return make([]byte, n) }

func run(buf []byte, copysize int) { writeLoop(buf) }
