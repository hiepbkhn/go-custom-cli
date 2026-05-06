package main

import (
	"encoding/json"
	"fmt"
	"os/exec"
)

type GPUInfo struct {
	Index       string `json:"index"`
	Name        string `json:"name"`
	MemoryTotal string `json:"memory_total"`
	MemoryUsed  string `json:"memory_used"`
	MemoryFree  string `json:"memory_free"`
	Temperature string `json:"temperature"`
	GPUUtil     string `json:"gpu_utilization"`
	PowerDraw   string `json:"power_draw"`
	PowerLimit  string `json:"power_limit"`
}

func main() {
	cmd := exec.Command("nvidia-smi",
		"--query-gpu=index,name,memory.total,memory.used,memory.free,temperature.gpu,utilization.gpu,power.draw,power.limit",
		"--format=csv,noheader,nounits")

	output, err := cmd.Output()
	if err != nil {
		fmt.Printf("Error running nvidia-smi: %v\n", err)
		fmt.Println("Make sure NVIDIA drivers are installed and nvidia-smi is available.")
		return
	}

	gpus := parseGPUInfo(string(output))

	if len(gpus) == 0 {
		fmt.Println("No NVIDIA GPUs detected.")
		return
	}

	fmt.Println("=== NVIDIA GPU Information ===")
	fmt.Println()

	for _, gpu := range gpus {
		printGPUInfo(gpu)
	}
}

func parseGPUInfo(output string) []GPUInfo {
	var gpus []GPUInfo

	lines := splitLines(output)
	for _, line := range lines {
		if line == "" {
			continue
		}
		fields := splitCSV(line)
		if len(fields) >= 9 {
			gpus = append(gpus, GPUInfo{
				Index:       fields[0],
				Name:        fields[1],
				MemoryTotal: fields[2],
				MemoryUsed:  fields[3],
				MemoryFree:  fields[4],
				Temperature: fields[5],
				GPUUtil:     fields[6],
				PowerDraw:   fields[7],
				PowerLimit:  fields[8],
			})
		}
	}
	return gpus
}

func printGPUInfo(gpu GPUInfo) {
	data, _ := json.MarshalIndent(gpu, "", "  ")
	fmt.Println(string(data))
	fmt.Println()
}

func splitLines(s string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			lines = append(lines, s[start:i])
			start = i + 1
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}

func splitCSV(line string) []string {
	var fields []string
	var current string
	inQuotes := false

	for i := 0; i < len(line); i++ {
		c := line[i]
		if c == '"' {
			inQuotes = !inQuotes
		} else if c == ',' && !inQuotes {
			fields = append(fields, trimSpace(current))
			current = ""
		} else {
			current += string(c)
		}
	}
	fields = append(fields, trimSpace(current))
	return fields
}

func trimSpace(s string) string {
	start := 0
	end := len(s)
	for start < end && (s[start] == ' ' || s[start] == '\t') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t') {
		end--
	}
	return s[start:end]
}
