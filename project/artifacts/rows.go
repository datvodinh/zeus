package artifacts

import (
	"context"
	"encoding/json"
	"strings"
	"unicode/utf8"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

const (
	rowKeyMax   = 200
	rowValueMax = 8 << 10
	// rowsMax is the rows one artifact keeps: a page's data, not a database.
	rowsMax = 1000
)

// RowPB is a row of a page's data as the apps and the page see it.
func RowPB(r store.ArtifactRow) *pb.ArtifactRow {
	return &pb.ArtifactRow{Key: r.Key, ValueJson: string(r.Value), By: r.ByName, UpdatedMs: pgval.Ms(r.UpdatedAt)}
}

func checkRow(key, value string) error {
	if key == "" || utf8.RuneCountInString(key) > rowKeyMax || strings.ContainsAny(key, "\n\r") {
		return bad("a row's key is one line of 1 to %d characters", rowKeyMax)
	}
	if len(value) > rowValueMax {
		return wire.Errf("too_big", "a row's value is at most %d KB of JSON", rowValueMax>>10)
	}
	if !json.Valid([]byte(value)) {
		return bad("a row's value is JSON, such as {\"done\": true} or \"text\"")
	}
	return nil
}

// Rows are a page's data, by key.
func (s *Service) Rows(ctx context.Context, project, name string) ([]*pb.ArtifactRow, error) {
	if _, err := s.q.GetArtifact(ctx, store.GetArtifactParams{ProjectID: project, Name: name}); err != nil {
		return nil, notFound(err, "the project has no artifact "+name)
	}
	rs, err := s.q.ListArtifactRows(ctx, store.ListArtifactRowsParams{ProjectID: project, Name: name})
	if err != nil {
		return nil, err
	}
	out := make([]*pb.ArtifactRow, 0, len(rs))
	for _, r := range rs {
		out = append(out, RowPB(r))
	}
	return out, nil
}

// PutRow keeps a row of a page's data in place of the one with its key, naming who wrote it, and tells the apps.
func (s *Service) PutRow(ctx context.Context, by, project, name, key, value string) (*pb.ArtifactRow, error) {
	if err := checkRow(key, value); err != nil {
		return nil, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.q.WithTx(tx)
	if _, err := q.GetArtifact(ctx, store.GetArtifactParams{ProjectID: project, Name: name}); err != nil {
		return nil, notFound(err, "the project has no artifact "+name)
	}
	n, err := q.CountArtifactRows(ctx, store.CountArtifactRowsParams{ProjectID: project, Name: name, Key: key})
	if err != nil {
		return nil, err
	}
	if n >= rowsMax {
		return nil, wire.Errf("too_many", "%s keeps at most %d rows: delete one first", name, rowsMax)
	}
	r, err := q.PutArtifactRow(ctx, store.PutArtifactRowParams{ProjectID: project, Name: name, Key: key, Value: []byte(value), ByName: by})
	if err != nil {
		return nil, err
	}
	a, err := q.TouchArtifactRows(ctx, store.TouchArtifactRowsParams{ProjectID: project, Name: name})
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	s.rowsChanged(ctx, a)
	return RowPB(r), nil
}

// DeleteRow takes a row of a page's data away; one that is not there is no error.
func (s *Service) DeleteRow(ctx context.Context, project, name, key string) error {
	n, err := s.q.DeleteArtifactRow(ctx, store.DeleteArtifactRowParams{ProjectID: project, Name: name, Key: key})
	if err != nil || n == 0 {
		if _, gerr := s.q.GetArtifact(ctx, store.GetArtifactParams{ProjectID: project, Name: name}); gerr != nil {
			return notFound(gerr, "the project has no artifact "+name)
		}
		return err
	}
	a, err := s.q.TouchArtifactRows(ctx, store.TouchArtifactRowsParams{ProjectID: project, Name: name})
	if err != nil {
		return err
	}
	s.rowsChanged(ctx, a)
	return nil
}

// rowsChanged puts the artifact's record in the project's chat again, at the same version with the time of its rows'
// last change: an open page reads them again, and nothing else in the apps moves.
func (s *Service) rowsChanged(ctx context.Context, a store.Artifact) {
	v, err := s.q.GetArtifactVersion(ctx, store.GetArtifactVersionParams{ProjectID: a.ProjectID, Name: a.Name, Version: a.Version})
	if err != nil {
		return
	}
	out := PB(liveRow(a, v), s.threadTitle(ctx, a.ThreadID))
	s.host.Emit(ctx, eventlog.ChatStream(a.ProjectID), &pb.StreamEvent{
		Id: "art:" + a.Name, Body: &pb.StreamEvent_ArtifactChanged{ArtifactChanged: &pb.ArtifactChanged{Artifact: out}},
	})
}
