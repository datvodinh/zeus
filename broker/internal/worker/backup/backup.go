// Package backup keeps a sealed backup of each project in the broker. A backup is made on the computer that holds
// the project and sealed there for the key your recovery phrase makes; the broker keeps the sealed bytes in its blob
// store and can open none of them. Only the public half of that key is ever here.
package backup

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/protobuf/proto"

	"example.com/app/broker/internal/gateway/homes"
	"example.com/app/broker/internal/metrics"
	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/patient"
	pb "example.com/app/shared/gen/protocolv1"
)

// keySetting is the settings row that holds the key backups are sealed for, as a JSON string (base64).
const keySetting = "backup.key"

// Service makes and keeps the backups, one project at a time.
type Service struct {
	pool  patient.Reads
	homes *homes.Service
	blobs Store
	// max is the largest backup kept, 0 for no limit: a bigger one is refused and the one before stays.
	max int64
	// every is how often a project that keeps changing is backed up again.
	every  time.Duration
	logger *slog.Logger
	// going is taken while a pass runs; later holds back a project that was just backed up or could not be.
	going chan struct{}
	later map[string]time.Time
	hooks Hooks
	// heads are the sealed data keys of the backups kept, by project, so a list reads nothing from the store.
	mu    sync.Mutex
	heads map[string][]byte
	// goneFor is how long a backup outlives its project in no place (goneFor, 7 days).
	goneFor time.Duration
}

func New(pool *pgxpool.Pool, h *homes.Service, blobs Store, every time.Duration, maxBytes int64, hooks Hooks, logger *slog.Logger) *Service {
	return &Service{
		hooks: hooks, pool: patient.New(pool), homes: h, blobs: blobs, max: maxBytes, every: every, logger: logger,
		going: make(chan struct{}, 1), later: map[string]time.Time{}, heads: map[string][]byte{}, goneFor: goneFor,
	}
}

var projectID = regexp.MustCompile(`^[A-Za-z0-9_]{1,64}$`)

// KeyID is the short name of a key: the start of its hash.
func KeyID(key []byte) string {
	if len(key) == 0 {
		return ""
	}
	sum := sha256.Sum256(key)
	return hex.EncodeToString(sum[:8])
}

// key is the key backups are sealed for, nil when they are off.
func (s *Service) key(ctx context.Context) []byte {
	var raw []byte
	if err := s.pool.QueryRow(ctx, `SELECT value FROM settings WHERE key = $1`, keySetting).Scan(&raw); err != nil {
		return nil
	}
	var b64 string
	if json.Unmarshal(raw, &b64) != nil {
		return nil
	}
	key, err := base64.StdEncoding.DecodeString(b64)
	if err != nil || len(key) != 32 {
		return nil
	}
	return key
}

// SetKey sets the key backups are sealed for, or turns them off with an empty one.
func (s *Service) SetKey(ctx context.Context, b64 string) error {
	if b64 != "" {
		if key, err := base64.StdEncoding.DecodeString(b64); err != nil || len(key) != 32 {
			return wire.Errf("bad_request", "the backup key is 32 bytes, base64")
		}
	}
	raw, err := json.Marshal(b64)
	if err != nil {
		return err
	}
	if _, err = s.pool.Exec(ctx, `INSERT INTO settings (key, value) VALUES ($1, $2) ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value`, keySetting, raw); err != nil || b64 != "" {
		return err
	}
	return s.drop(ctx)
}

// drop deletes every backup: backups were turned off. It waits for a pass that is running, so none is made after.
func (s *Service) drop(ctx context.Context) error {
	select {
	case s.going <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	}
	defer func() { <-s.going }()
	if _, err := s.pool.Exec(ctx, `DELETE FROM project_backups`); err != nil {
		return err
	}
	clear(s.later)
	s.forgetHead("")
	names, err := s.blobs.Names("backup-")
	if err != nil {
		return err
	}
	var failed []error
	for _, n := range names {
		failed = append(failed, s.blobs.Delete(n))
	}
	return errors.Join(failed...)
}

// Forget deletes the backup of a project that was deleted. It waits for a pass that is running, so the backup is
// not made again after.
func (s *Service) Forget(ctx context.Context, project string) error {
	if !projectID.MatchString(project) {
		return nil
	}
	select {
	case s.going <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	}
	defer func() { <-s.going }()
	return s.forget(ctx, project)
}

// forget deletes a project's backup and its row; the caller holds going.
func (s *Service) forget(ctx context.Context, project string) error {
	delete(s.later, project)
	if _, err := s.pool.Exec(ctx, `DELETE FROM project_backups WHERE project_id = $1`, project); err != nil {
		return err
	}
	s.forgetHead(project)
	return s.blobs.Delete(Name(project))
}

// Has says whether a backup of a project is kept.
func (s *Service) Has(ctx context.Context, project string) (bool, error) {
	var has bool
	err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM project_backups WHERE project_id = $1)`, project).Scan(&has)
	return has, err
}

// Newest is when the newest backup was made, false when there is none.
func (s *Service) Newest(ctx context.Context) (time.Time, bool) {
	var at *time.Time
	if err := s.pool.QueryRow(ctx, `SELECT max(made_at) FROM project_backups`).Scan(&at); err != nil || at == nil {
		return time.Time{}, false
	}
	return *at, true
}

// List is the key backups are sealed for and the newest backup of each project.
func (s *Service) List(ctx context.Context) (*pb.Backups, error) {
	out := &pb.Backups{}
	if key := s.key(ctx); key != nil {
		out.PublicKey = base64.StdEncoding.EncodeToString(key)
	}
	rows, err := s.pool.Query(ctx, `SELECT project_id, key_id, bytes, made_at FROM project_backups ORDER BY project_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		b := &pb.Backup{}
		var at time.Time
		if err := rows.Scan(&b.Project, &b.KeyId, &b.Bytes, &at); err != nil {
			return nil, err
		}
		b.AtMs = at.UnixMilli()
		b.SealedKey = s.sealedKey(b.Project)
		out.Backups = append(out.Backups, b)
	}
	if err := rows.Err(); err != nil || out.PublicKey == "" {
		return out, err
	}
	// While backups are on, a project that has none yet is listed too, with the computer it waits for.
	for _, p := range s.homes.HeldProjects(ctx) {
		if slices.ContainsFunc(out.Backups, func(b *pb.Backup) bool { return b.Project == p.Project }) {
			continue
		}
		b := &pb.Backup{Project: p.Project}
		if !s.hooks.Online(p.Machine) {
			b.WaitsFor = p.Machine
		}
		out.Backups = append(out.Backups, b)
	}
	slices.SortFunc(out.Backups, func(a, b *pb.Backup) int { return strings.Compare(a.Project, b.Project) })
	return out, nil
}

// retryAfter is how long a project that could not be backed up is left alone.
const retryAfter = time.Minute

// Pass backs up each project that changed since its last backup, or whose backup is sealed for another key, when
// its computer is connected, and deletes the backups of projects that are gone. A pass that finds another still
// running does nothing.
func (s *Service) Pass(ctx context.Context) {
	select {
	case s.going <- struct{}{}:
	default:
		return
	}
	defer func() { <-s.going }()
	key := s.key(ctx)
	if key == nil {
		return
	}
	s.dropGone(ctx, time.Now())
	for _, p := range s.homes.HeldProjects(ctx) {
		if !s.homes.Running(p.Machine) || !projectID.MatchString(p.Project) || time.Now().Before(s.later[p.Project]) {
			continue
		}
		mark, err := s.homes.Ask(ctx, p.Machine, &pb.HostFrame{Kind: tunnel.KindCopyMark, Body: []byte(p.Project)})
		if err != nil {
			continue
		}
		var had, hadKey string
		err = s.pool.QueryRow(ctx, `SELECT mark, key_id FROM project_backups WHERE project_id = $1`, p.Project).Scan(&had, &hadKey)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if had == string(mark) && hadKey == KeyID(key) {
			continue
		}
		done, free := s.homes.Give(p.Machine)
		if !free {
			continue
		}
		start := time.Now()
		n, err := s.make(ctx, p.Project, p.Machine, key)
		done()
		if err != nil {
			s.later[p.Project] = time.Now().Add(retryAfter)
			metrics.BackupFailed()
			s.logger.Warn("project not backed up", "project", p.Project, "err", err)
			continue
		}
		s.later[p.Project] = time.Now().Add(s.every)
		s.logger.Info("project backed up", "project", p.Project, "bytes", n, "took", time.Since(start).String())
	}
}

// make has the project's computer give a sealed snapshot and keeps it in place of the backup before.
func (s *Service) make(ctx context.Context, project, machine string, key []byte) (n int64, err error) {
	ask := func(kind string, body []byte) ([]byte, error) {
		return s.homes.AskFor(ctx, machine, &pb.HostFrame{Kind: kind, Body: body}, time.Minute)
	}
	begin, _ := json.Marshal(tunnel.BackupBegin{Project: project, Key: key})
	mark, err := ask(tunnel.KindBackupOutBegin, begin)
	if err != nil {
		return 0, err
	}
	defer func() {
		actx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
		defer cancel()
		_, _ = s.homes.Ask(actx, machine, &pb.HostFrame{Kind: tunnel.KindMoveOutAbort, Body: []byte(project)})
	}()
	n, err = s.keep(project, func() ([]byte, bool, error) {
		body, err := ask(tunnel.KindMoveOutNext, []byte(project))
		if err != nil || len(body) == 0 {
			return nil, err == nil, err
		}
		f := &pb.HostFrame{}
		if err := proto.Unmarshal(body, f); err != nil {
			return nil, false, err
		}
		if f.Kind != tunnel.KindBackupPiece {
			return nil, false, fmt.Errorf("a piece of kind %q in a backup", f.Kind)
		}
		return f.Body, false, nil
	})
	if err != nil {
		return 0, err
	}
	_, err = s.pool.Exec(ctx, `INSERT INTO project_backups (project_id, machine_id, mark, key_id, bytes) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (project_id) DO UPDATE SET machine_id = EXCLUDED.machine_id, mark = EXCLUDED.mark, key_id = EXCLUDED.key_id, bytes = EXCLUDED.bytes, made_at = now()`,
		project, machine, string(mark), KeyID(key), n)
	return n, err
}
