package webstack

import (
	"fmt"
	"maps"
	"net/http"
	"os"
	"slices"
	"strings"

	"example.com/app/e2e/stack"
)

// logRoutes give a broker's logs, its own and each computer's with the harness calls there, for a test that failed.
func (ws *webStack) logRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /broker/{id}/logs", func(w http.ResponseWriter, r *http.Request) {
		wb, err := ws.get(r.PathValue("id"))
		if err != nil {
			reply(w, nil, err)
			return
		}
		ws.mu.Lock()
		machines := maps.Clone(wb.machines)
		if machines == nil {
			machines = map[string]*stack.Machine{}
		}
		if wb.coord != nil {
			machines["coordinator"] = wb.coord
		}
		ws.mu.Unlock()
		var out strings.Builder
		section(&out, "broker log", procLog(wb.b.Proc))
		names := make([]string, 0, len(machines))
		for name := range machines {
			names = append(names, name)
		}
		slices.Sort(names)
		for _, name := range names {
			m := machines[name]
			section(&out, name+" log", procLog(m.Proc))
			section(&out, name+" harness calls", lastLines(m.Calls(), 60))
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte(out.String()))
	})
}

func section(out *strings.Builder, title, body string) {
	fmt.Fprintf(out, "---- %s ----\n%s\n", title, body)
}

func procLog(p *stack.Proc) string {
	if p == nil {
		return "(not running)"
	}
	b, err := os.ReadFile(p.Log)
	if err != nil {
		return err.Error()
	}
	return lastLines(string(b), 300)
}

func lastLines(s string, n int) string {
	ls := strings.Split(strings.TrimRight(s, "\n"), "\n")
	return strings.Join(ls[max(0, len(ls)-n):], "\n")
}
