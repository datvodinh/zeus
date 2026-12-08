//go:build linux || windows

package hardware

import "strings"

// nvidia is the first NVIDIA card's name with its memory, where the vendor's tool is installed.
func nvidia() string {
	line, _, _ := strings.Cut(run("nvidia-smi", "--query-gpu=name,memory.total", "--format=csv,noheader"), "\n")
	name, mem, ok := strings.Cut(line, ",")
	if !ok {
		return strings.TrimSpace(line)
	}
	return strings.TrimSpace(name) + " · " + strings.TrimSpace(mem)
}
