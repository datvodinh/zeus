package files

import (
	"bytes"
	"context"
	"strings"
	"unicode/utf8"

	"example.com/app/shared/common/secrets"
	"example.com/app/shared/common/text"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
)

// The coordinator's tools.

func (s *Service) Tool(ctx context.Context, project, tool string, args map[string]any) (map[string]any, error) {
	str := func(k string) string { v, _ := args[k].(string); return v }
	switch tool {
	case "files_list":
		refs, _, err := s.listFiles(ctx, project, nil)
		if err != nil {
			return nil, err
		}
		prefix := strings.TrimPrefix(str("prefix"), "./")
		var out []fileRef
		for _, f := range refs {
			if strings.HasPrefix(f.Path, prefix) && (!strings.HasPrefix(f.Path, trashDir) || strings.HasPrefix(prefix, trashDir)) {
				out = append(out, f)
			}
		}
		return map[string]any{"files": out, "count": len(out)}, nil
	case "files_read":
		var buf bytes.Buffer
		if err := s.readFile(ctx, project, nil, str("path"), &buf); err != nil {
			return nil, err
		}
		b := buf.Bytes()
		if !utf8.Valid(b) {
			return map[string]any{"path": str("path"), "binary": true, "size": len(b)}, nil
		}
		out := map[string]any{"path": str("path"), "size": len(b)}
		if len(b) > readMax {
			b, out["truncated"] = b[:readMax], true
		}
		out["text"] = string(b)
		if f, err := s.q.GetFile(ctx, store.GetFileParams{ProjectID: project, Path: str("path")}); err == nil {
			out["version"] = f.Version
		}
		return out, nil
	case "files_write":
		body := str("text")
		if secrets.Match([]byte(body)) {
			return nil, bad("that looks like a secret; project files never hold credentials")
		}
		base := int32(-1)
		if v, ok := args["if_version"].(float64); ok {
			base = int32(v)
		}
		f, conflict, err := s.putFile(ctx, project, str("path"), base, strings.NewReader(body), "coordinator", "", "coordinator")
		if err != nil {
			return nil, err
		}
		return map[string]any{"path": f.Path, "version": f.Version, "conflict": conflict}, nil
	case "files_delete":
		if err := s.trashFile(ctx, project, str("path"), -1); err != nil {
			return nil, err
		}
		return map[string]any{"ok": true, "moved_to": trashDir + str("path")}, nil
	case "files_search":
		return s.searchFiles(ctx, project, str("query"), str("prefix"))
	case "files_review":
		return s.review(ctx, project, args)
	}
	return nil, wire.Errf("not_found", "unknown files tool %s", tool)
}

// searchFiles is grep over the folder's text files: lines holding every word, case-insensitive.
func (s *Service) searchFiles(ctx context.Context, project, query, prefix string) (map[string]any, error) {
	words := strings.Fields(strings.ToLower(query))
	if len(words) == 0 {
		return nil, bad("query is empty")
	}
	refs, gen, err := s.listFiles(ctx, project, nil)
	if err != nil {
		return nil, err
	}
	type hit struct {
		Path string `json:"path"`
		Line int    `json:"line"`
		Text string `json:"text"`
	}
	var hits []hit
	for _, f := range refs {
		if !strings.HasPrefix(f.Path, prefix) || strings.HasPrefix(f.Path, trashDir) || f.Size > 1<<20 {
			continue
		}
		b, ok := gen[f.Path]
		if !ok {
			var buf bytes.Buffer
			if err := s.readFile(ctx, project, nil, f.Path, &buf); err != nil {
				continue
			}
			b = buf.Bytes()
		}
		if !utf8.Valid(b) {
			continue
		}
		for i, l := range strings.Split(string(b), "\n") {
			low := strings.ToLower(l)
			all := true
			for _, w := range words {
				if !strings.Contains(low, w) {
					all = false
					break
				}
			}
			if all {
				hits = append(hits, hit{Path: f.Path, Line: i + 1, Text: text.OneLine(l, 200)})
				if len(hits) >= 50 {
					return map[string]any{"hits": hits, "count": len(hits), "more": true}, nil
				}
			}
		}
	}
	return map[string]any{"hits": hits, "count": len(hits)}, nil
}
