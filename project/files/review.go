package files

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
)

// review is files_review: the coordinator shows, accepts or rejects proposals by id.
func (s *Service) review(ctx context.Context, project string, args map[string]any) (map[string]any, error) {
	action, _ := args["action"].(string)
	note, _ := args["note"].(string)
	if action != "show" && action != "accept" && action != "reject" {
		return nil, bad("action is show, accept or reject")
	}
	list := proposalIDs(args)
	if len(list) == 0 {
		return nil, bad("ids: the proposals' ids, separated by spaces, as your context or the wake lists them")
	}
	var results []map[string]any
	for _, id := range list {
		fp, err := s.q.GetFileProposal(ctx, id)
		if err != nil || fp.ProjectID != project {
			results = append(results, map[string]any{"id": id, "error": "no such proposal"})
			continue
		}
		if fp.Status != "proposed" {
			results = append(results, map[string]any{"id": id, "path": fp.Path, "status": fp.Status, "note": fp.Note})
			continue
		}
		switch action {
		case "show":
			results = append(results, s.showProposal(ctx, fp))
		case "accept":
			out, err := s.acceptProposal(ctx, fp)
			if err != nil {
				return nil, err
			}
			results = append(results, out)
		case "reject":
			s.closeProposal(ctx, fp, "rejected", note)
			results = append(results, map[string]any{"id": id, "path": fp.Path, "status": "rejected"})
		}
	}
	return map[string]any{"results": results}, nil
}

func proposalIDs(args map[string]any) []string {
	var out []string
	switch v := args["ids"].(type) {
	case string:
		out = strings.FieldsFunc(v, func(r rune) bool { return r == ' ' || r == ',' || r == '\n' })
	case []any:
		for _, x := range v {
			if id, ok := x.(string); ok && id != "" {
				out = append(out, id)
			}
		}
	}
	if id, _ := args["id"].(string); id != "" {
		out = append(out, id)
	}
	return out
}

// acceptProposal writes a proposal over the version it was made from. When the file moved on it writes nothing and
// is stale, with the proposed text, so the coordinator can merge it into the current version itself.
func (s *Service) acceptProposal(ctx context.Context, fp store.FileProposal) (map[string]any, error) {
	if key, ok := stagedKey(fp.Blob); ok {
		return s.acceptStaged(ctx, fp, key)
	}
	out := map[string]any{"id": fp.ID, "path": fp.Path}
	var (
		f        store.ProjectFile
		proposed []byte
	)
	if !fp.Deleted {
		var buf bytes.Buffer
		if err := s.blobs.Get(fp.ProjectID, fp.Blob, &buf); err != nil {
			return nil, err
		}
		proposed = buf.Bytes()
	}
	cur, cerr := s.q.GetFile(ctx, store.GetFileParams{ProjectID: fp.ProjectID, Path: fp.Path})
	err := errStale
	if onItsBase(fp, cur, cerr == nil) {
		// The version that has the content now: a write in between moves it, and the write below is then stale too.
		at := cur.Version
		switch {
		case fp.Deleted:
			err = s.trashFile(ctx, fp.ProjectID, fp.Path, at)
		default:
			f, _, err = s.writeFile(ctx, fp.ProjectID, fp.Path, at, true, bytes.NewReader(proposed), "thread", fp.ThreadID, "thread")
		}
	}
	var we *wire.Error
	switch {
	case errors.Is(err, errStale), errors.Is(err, errFileConflict), errors.As(err, &we) && we.Code == "not_found":
		s.closeProposal(ctx, fp, "stale", "")
		out["status"] = "stale"
		now := "is gone"
		if cur, cerr := s.q.GetFile(ctx, store.GetFileParams{ProjectID: fp.ProjectID, Path: fp.Path}); cerr == nil {
			now = fmt.Sprintf("is at version %d", cur.Version)
			out["current_version"] = cur.Version
		}
		out["note"] = fmt.Sprintf("Nothing was written: %s %s and this was made from version %d. Merge it into the current "+
			"version with files_write if it is still wanted, or tell the thread.", fp.Path, now, fp.BaseVersion)
		if len(proposed) > 0 && utf8.Valid(proposed) {
			if len(proposed) > readMax {
				proposed, out["truncated"] = proposed[:readMax], true
			}
			out["text"] = string(proposed)
		}
		return out, nil
	case err != nil:
		return nil, err
	}
	s.closeProposal(ctx, fp, "accepted", "")
	out["status"] = "accepted"
	if !fp.Deleted {
		out["version"] = f.Version
	}
	return out, nil
}

// showProposal is a proposal with what it changes: a diff against the current version for text, else its size.
func (s *Service) showProposal(ctx context.Context, fp store.FileProposal) map[string]any {
	out := map[string]any{"id": fp.ID, "path": fp.Path, "thread": fp.ThreadID, "base_version": fp.BaseVersion, "what": s.proposalLine(ctx, fp)}
	if fp.Deleted {
		return out
	}
	if inStaging(fp.Blob) {
		out["binary"], out["size"], out["staged"] = true, fp.Size, true
		return out
	}
	var buf bytes.Buffer
	if err := s.blobs.Get(fp.ProjectID, fp.Blob, &buf); err != nil {
		out["error"] = "its bytes are not readable: " + err.Error()
		return out
	}
	proposed := buf.Bytes()
	if !utf8.Valid(proposed) {
		out["binary"], out["size"] = true, len(proposed)
		return out
	}
	var current []byte
	if cur, err := s.q.GetFile(ctx, store.GetFileParams{ProjectID: fp.ProjectID, Path: fp.Path}); err == nil {
		out["current_version"] = cur.Version
		current, _ = s.bytesOf(ctx, cur)
	}
	if d, ok := lineDiff(string(current), string(proposed)); ok && utf8.Valid(current) {
		if len(d) > readMax {
			d, out["truncated"] = d[:readMax], true
		}
		out["diff"] = d
		return out
	}
	if len(proposed) > readMax {
		proposed, out["truncated"] = proposed[:readMax], true
	}
	out["text"] = string(proposed)
	return out
}

// diffCells bounds the comparison table, so a huge file is shown whole instead of compared.
const diffCells = 1 << 20

// lineDiff is a unified diff of two texts with two lines of context around each change; false when they are too
// long to compare here.
func lineDiff(a, b string) (string, bool) {
	x, y := strings.Split(a, "\n"), strings.Split(b, "\n")
	if a == "" {
		x = nil
	}
	n, m := len(x), len(y)
	if (n+1)*(m+1) > diffCells {
		return "", false
	}
	lcs := make([][]int32, n+1)
	for i := range lcs {
		lcs[i] = make([]int32, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if x[i] == y[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	type op struct {
		k    byte
		line string
	}
	var ops []op
	for i, j := 0, 0; i < n || j < m; {
		switch {
		case i < n && j < m && x[i] == y[j]:
			ops = append(ops, op{' ', x[i]})
			i, j = i+1, j+1
		case i < n && (j == m || lcs[i+1][j] >= lcs[i][j+1]):
			ops = append(ops, op{'-', x[i]})
			i++
		default:
			ops = append(ops, op{'+', y[j]})
			j++
		}
	}
	keep := make([]bool, len(ops))
	for k, o := range ops {
		if o.k != ' ' {
			for c := max(0, k-2); c <= min(len(ops)-1, k+2); c++ {
				keep[c] = true
			}
		}
	}
	var sb strings.Builder
	gap := false
	for k, o := range ops {
		if !keep[k] {
			gap = true
			continue
		}
		if gap && sb.Len() > 0 {
			sb.WriteString("@@\n")
		}
		gap = false
		sb.WriteByte(o.k)
		sb.WriteString(o.line)
		sb.WriteByte('\n')
	}
	return sb.String(), true
}
