package kit

import (
	"os"
	"path/filepath"
	"strings"

	"example.com/app/e2e/stack"
)

const WorkerChat = `{"rules":[
 {"match":["one more thing"],"steps":[{"text":"Resumed and did one more thing.","chunk_ms":150}]},
 {"match":["Can you add a second line?"],"steps":[{"text":"Added the second line."}]},
 {"match":["start: chat"],"steps":[{"text":"First turn done."}]},
 {"match":["start: figma"],"steps":[{"text":"Opened Figma."}]},
 {"match":["start: model"],"steps":[{"text":"On the first model."}]},
 {"match":["which model"],"steps":[{"text":"Still here."}]}
]}`

// Blobs are the sealed blobs that a project's computer keeps, such as the saved work of its threads.
func Blobs(host *stack.Coordinator) (files []string) {
	dir := filepath.Join(host.State, "project", "blobs", "objects")
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		if !strings.HasPrefix(e.Name(), ".") {
			files = append(files, filepath.Join(dir, e.Name()))
		}
	}
	return files
}
