package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

func main() {
	showDevice := flag.Bool("device", false, "Show RAM device info from DMI/SMBIOS")
	sizeMB := flag.Int("size", 1024, "Buffer size in MB")
	iter := flag.Int("iter", 3, "Number of iterations per benchmark")
	flag.Parse()

	if *showDevice {
		showDeviceInfo()
		return
	}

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

// ── dmidecode device info ──────────────────────────────────────────────

type memoryDevice struct {
	Locator            string
	Size               string
	Type               string
	Speed              string
	ConfiguredSpeed    string
	Manufacturer       string
	PartNumber         string
}

func printDeviceInfo(devices []memoryDevice) {
	var totalGB uint64
	fmt.Println("=== Memory Devices ===")
	for _, d := range devices {
		fmt.Printf("  %s\n", d.Locator)
		if d.Size != "" && d.Size != "No Module Installed" {
			fmt.Printf("    Size:         %s\n", d.Size)
			totalGB += parseSizeMB(d.Size)
		} else {
			fmt.Printf("    Size:         Not Installed\n")
		}
		if d.Type != "" {
			fmt.Printf("    Type:         %s\n", d.Type)
		}
		if d.Speed != "" {
			fmt.Printf("    Speed:        %s\n", d.Speed)
		}
		if d.ConfiguredSpeed != "" && d.ConfiguredSpeed != d.Speed {
			fmt.Printf("    Configured:   %s\n", d.ConfiguredSpeed)
		}
		if d.Manufacturer != "" && d.Manufacturer != "Not Specified" {
			fmt.Printf("    Manufacturer: %s\n", d.Manufacturer)
		}
		if d.PartNumber != "" && d.PartNumber != "Not Specified" && d.PartNumber != "PartNum0" {
			fmt.Printf("    Part Number:  %s\n", d.PartNumber)
		}
		fmt.Println()
	}

	populated := 0
	for _, d := range devices {
		if d.Size != "" && d.Size != "No Module Installed" {
			populated++
		}
	}
	fmt.Printf("Total: %d GB across %d slot(s)\n", totalGB, populated)
}

func showDeviceInfo() {
	output, err := exec.Command("dmidecode", "--type", "memory").Output()
	if err == nil {
		devices := parseMemoryDevices(string(output))
		printDeviceInfo(devices)
		return
	}

	// Fallback: read /proc/meminfo when dmidecode is unavailable
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: dmidecode failed (%v) and /proc/meminfo unavailable\n", err)
		os.Exit(1)
	}
	fmt.Println("=== Memory Info (dmidecode unavailable, showing /proc/meminfo) ===")
	fmt.Println()
	for _, line := range strings.Split(string(data), "\n") {
		if line != "" {
			fmt.Println(" ", line)
		}
	}
}

func parseMemoryDevices(output string) []memoryDevice {
	var devices []memoryDevice
	var current memoryDevice
	inDevice := false
	seenHandle := false

	lines := strings.Split(output, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		// A Handle line marks the boundary between DMI sections.
		// If we're inside a Memory Device block and hit a Handle,
		// set seenHandle so the *next* line tells us whether to
		// finalize the device (non-"Memory Device") or continue.
		if strings.HasPrefix(line, "Handle") {
			if inDevice {
				seenHandle = true
			}
			continue
		}

		if seenHandle {
			seenHandle = false
			if trimmed != "Memory Device" {
				// We've crossed into a different DMI section.
				devices = append(devices, current)
				current = memoryDevice{}
				inDevice = false
				continue
			}
			// It IS another Memory Device: flush the previous device
			// and start a new one.
			devices = append(devices, current)
			current = memoryDevice{}
			// inDevice stays true, we'll collect below
		}

		if trimmed == "Memory Device" {
			if !inDevice {
				current = memoryDevice{}
				inDevice = true
			}
			continue
		}

		if !inDevice {
			continue
		}

		if trimmed == "" {
			continue
		}

		if idx := strings.Index(trimmed, ":"); idx >= 0 {
			key := strings.TrimSpace(trimmed[:idx])
			val := strings.TrimSpace(trimmed[idx+1:])

			switch key {
			case "Locator":
				current.Locator = val
			case "Size":
				current.Size = val
			case "Type":
				current.Type = val
			case "Speed":
				current.Speed = val
			case "Configured Memory Speed":
				current.ConfiguredSpeed = val
			case "Manufacturer":
				current.Manufacturer = val
			case "Part Number":
				current.PartNumber = val
			}
		}
	}
	if inDevice {
		devices = append(devices, current)
	}
	return devices
}

func parseSizeMB(size string) uint64 {
	// dmidecode formats: "16384 MB", "32 GB", "No Module Installed"
	fields := strings.Fields(size)
	if len(fields) < 2 {
		return 0
	}
	var val uint64
	fmt.Sscanf(fields[0], "%d", &val)
	unit := strings.ToUpper(fields[1])
	switch unit {
	case "GB":
		return val
	case "MB":
		return val / 1024
	default:
		return 0
	}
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
