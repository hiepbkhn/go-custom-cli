package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"
	"time"
)

func main() {
	sizeMB := flag.Int("size", 1024, "Buffer size in MB")
	iter := flag.Int("iter", 3, "Number of iterations per benchmark")
	flag.Parse()

	if *sizeMB <= 0 {
		fmt.Fprintln(os.Stderr, "Error: -size must be positive")
		os.Exit(1)
	}
	if *iter <= 0 {
		fmt.Fprintln(os.Stderr, "Error: -iter must be positive")
		os.Exit(1)
	}

	size := *sizeMB * 1024 * 1024

	src := make([]byte, size)
	dst := make([]byte, size)

	// Fill src with a known pattern so the OS actually commits the pages
	for i := range src {
		src[i] = byte(i)
	}

	runtime.GC()

	fmt.Printf("Buffer: %d MB\n\n", *sizeMB)

	fmt.Println("--- Read Bandwidth ---")
	readBW := benchRead(src, *iter)
	fmt.Printf(" Best:    %.2f GB/s\n\n", readBW)

	fmt.Println("--- Write Bandwidth ---")
	writeBW := benchWrite(dst, *iter)
	fmt.Printf(" Best:    %.2f GB/s\n\n", writeBW)

	fmt.Println("--- Copy Bandwidth ---")
	copyBW := benchCopy(src, dst, *iter)
	fmt.Printf(" Best:    %.2f GB/s\n\n", copyBW)
}

// benchRead measures sequential read bandwidth: copy from the large buffer
// into a small stack buffer. Writes to the stack buffer hit L1 cache so the
// bottleneck is main-memory reads.
func benchRead(buf []byte, iterations int) float64 {
	var best float64
	for i := 0; i < iterations; i++ {
		var chunk [4096]byte
		start := time.Now()
		for off := 0; off < len(buf); off += 4096 {
			end := off + 4096
			if end > len(buf) {
				end = len(buf)
			}
			copy(chunk[:], buf[off:end])
		}
		runtime.KeepAlive(chunk)
		elapsed := time.Since(start)
		bw := float64(len(buf)) / elapsed.Seconds() / (1024 * 1024 * 1024)
		if bw > best {
			best = bw
		}
		fmt.Printf("  Iter %d: %.2f GB/s\n", i+1, bw)
	}
	return best
}

// benchWrite measures sequential write bandwidth: fill the buffer with a
// small repeating pattern copied from a stack buffer.
func benchWrite(buf []byte, iterations int) float64 {
	var pattern [4096]byte
	for i := range pattern {
		pattern[i] = byte(i)
	}
	var best float64
	for i := 0; i < iterations; i++ {
		start := time.Now()
		for off := 0; off < len(buf); off += 4096 {
			end := off + 4096
			if end > len(buf) {
				end = len(buf)
			}
			copy(buf[off:end], pattern[:])
		}
		elapsed := time.Since(start)
		bw := float64(len(buf)) / elapsed.Seconds() / (1024 * 1024 * 1024)
		if bw > best {
			best = bw
		}
		fmt.Printf("  Iter %d: %.2f GB/s\n", i+1, bw)
	}
	return best
}

// benchCopy measures sequential copy bandwidth (memcpy): copy the entire
// source buffer into the destination buffer.
func benchCopy(src, dst []byte, iterations int) float64 {
	var best float64
	for i := 0; i < iterations; i++ {
		start := time.Now()
		copy(dst, src)
		elapsed := time.Since(start)
		// Both read-from + write-to count toward effective bandwidth.
		totalBytes := len(src) + len(dst)
		bw := float64(totalBytes) / elapsed.Seconds() / (1024 * 1024 * 1024)
		if bw > best {
			best = bw
		}
		fmt.Printf("  Iter %d: %.2f GB/s\n", i+1, bw)
	}
	return best
}
