package main

import (
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/shirou/gopsutil/v3/process"
)

type processInfo struct {
	p    *process.Process
	rss  uint64
	tags []tagInfo
}

type tagInfo struct {
	p    *process.Process
	rss  uint64
	tags []tagInfo
}

func main() {
	compact := flag.Bool("compact", true, "Sum child RAM to parent and hide children")
	flag.Parse()

	procs, err := process.Processes()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting processes: %v\n", err)
		os.Exit(1)
	}

	memMap := make(map[int32]*process.Process)
	childMap := make(map[int32][]int32)

	for _, p := range procs {
		memMap[p.Pid] = p
		ppid, _ := p.Ppid()
		if ppid > 0 {
			childMap[ppid] = append(childMap[ppid], p.Pid)
		}
	}

	var rootEntries []processInfo
	for _, p := range memMap {
		ppid, _ := p.Ppid()
		if ppid == 0 {
			rss, _ := p.MemoryInfo()
			rootEntries = append(rootEntries, buildTree(p, rss.RSS, childMap, memMap, *compact))
		}
	}

	sort.Slice(rootEntries, func(i, j int) bool {
		return rootEntries[i].rss > rootEntries[j].rss
	})

	for _, entry := range rootEntries {
		printEntry(entry, 0, *compact)
	}
}

func buildTree(p *process.Process, rss uint64, childMap map[int32][]int32, memMap map[int32]*process.Process, compact bool) processInfo {
	entry := processInfo{
		p:   p,
		rss: rss,
	}

	children := childMap[p.Pid]
	if len(children) == 0 {
		return entry
	}

	var childRSS uint64
	var childInfos []tagInfo
	for _, cid := range children {
		if cp, exists := memMap[cid]; exists {
			cmem, _ := cp.MemoryInfo()
			if compact {
				childRSS += getNestedRss(cid, childMap, memMap)
			} else {
				child := buildTree(cp, cmem.RSS, childMap, memMap, compact)
				childInfos = append(childInfos, tagInfo{
					p:    cp,
					rss:  cmem.RSS + getDescendantsRss(cp.Pid, childMap, memMap),
					tags: child.tags,
				})
			}
		}
	}

	if compact {
		entry.rss = rss + childRSS
	} else {
		sort.Slice(childInfos, func(i, j int) bool {
			return childInfos[i].rss > childInfos[j].rss
		})
		entry.tags = childInfos
	}

	return entry
}

func getNestedRss(pid int32, childMap map[int32][]int32, memMap map[int32]*process.Process) uint64 {
	total := uint64(0)
	children := childMap[pid]
	for _, cid := range children {
		if cp, exists := memMap[cid]; exists {
			cmem, _ := cp.MemoryInfo()
			total += cmem.RSS
			total += getNestedRss(cid, childMap, memMap)
		}
	}
	return total
}

func getDescendantsRss(pid int32, childMap map[int32][]int32, memMap map[int32]*process.Process) uint64 {
	total := uint64(0)
	children := childMap[pid]
	for _, cid := range children {
		if cp, exists := memMap[cid]; exists {
			cmem, _ := cp.MemoryInfo()
			total += cmem.RSS
			total += getDescendantsRss(cid, childMap, memMap)
		}
	}
	return total
}

func printEntry(entry processInfo, depth int, compact bool) {
	printProcess(entry.p, depth, entry.rss)

	if !compact && len(entry.tags) > 0 {
		for _, tag := range entry.tags {
			printTag(tag, depth+1, compact)
		}
	}
}

func printTag(entry tagInfo, depth int, compact bool) {
	printProcess(entry.p, depth, entry.rss)

	if !compact && len(entry.tags) > 0 {
		for _, tag := range entry.tags {
			printTag(tag, depth+1, compact)
		}
	}
}

func printProcess(p *process.Process, depth int, rss uint64) {
	indent := strings.Repeat("  ", depth)
	memMB := float64(rss) / 1024 / 1024
	name, _ := p.Name()
	fmt.Printf("%s[%d] %s %.2f MB\n", indent, p.Pid, name, memMB)
}
