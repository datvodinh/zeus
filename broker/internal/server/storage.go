package server

import (
	"context"
	"log/slog"
	"maps"
	"path/filepath"
	"slices"
	"time"

	"example.com/app/broker/internal/metrics"
	"example.com/app/broker/pkg/bucket"
	"example.com/app/project/assets"
	"example.com/app/project/blob"
)

// WorkerBucket is how workers reach the broker's bucket: Public is the S3 address they use (the broker's own when
// empty), IAM where the S3 server's IAM API is (the S3 address when empty), and Key, when set, the one key every
// worker gets in place of keys of its own.
type WorkerBucket struct {
	Public, IAM string
	Key         bucket.Key
}

// openAssets opens the workspace's assets, <workspace>/assets/ in the broker's bucket, with the broker's own keys,
// and the service that gives each worker its keys to them. With no bucket a project's binaries stay sealed blobs
// and workers get no keys.
func (s *Server) openAssets(ctx context.Context, cfg *Config, log *slog.Logger) error {
	b := cfg.Blobs
	s.bucket = bucket.New(bucket.Config{
		Endpoint: b.Endpoint, Public: cfg.Workers.Public, Bucket: b.Bucket, Region: b.Region,
		AccessKey: b.AccessKey, SecretKey: b.SecretKey, IAM: cfg.Workers.IAM, WorkerKey: cfg.Workers.Key,
	}, s.workspace, log)
	if !b.Use() {
		return nil
	}
	st, err := assets.Open(assets.Config{
		Endpoint: b.Endpoint, Region: b.Region, Bucket: b.Bucket, AccessKey: b.AccessKey, SecretKey: b.SecretKey,
		Prefix: s.bucket.Prefix(),
	})
	if err != nil {
		return err
	}
	s.assets, s.assetStore = st, st
	go s.scopeWorkerKeys(context.WithoutCancel(ctx))
	return nil
}

// scopeWorkerKeys puts this version's policy on every worker's keys to the bucket: keys made before wrote the
// assets, which now only the broker writes.
func (s *Server) scopeWorkerKeys(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	ms, err := s.q.ListMachines(ctx)
	if err != nil {
		return
	}
	ids := make([]string, 0, len(ms))
	for _, m := range ms {
		ids = append(ids, m.ID)
	}
	s.bucket.Refresh(ctx, ids)
}

// dropKeys deletes the keys that removed computers have to the bucket.
func (s *Server) dropKeys(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	if removed, err := s.homes.RemovedComputers(ctx); err == nil {
		s.bucket.Drop(ctx, slices.Sorted(maps.Keys(removed)))
	}
}

// openBlobs opens a workspace's blob store: in its data folder, or in the broker's bucket under the workspace's
// own prefix. The store key is in the data folder either way.
func openBlobs(ctx context.Context, workspace string, cfg *Config) (*blob.Store, error) {
	dir := filepath.Join(cfg.DataDir, "blobs")
	var ks blob.KeySealer
	if s := cfg.VaultKeys.Sealer(workspace, "blob.key"); s != nil {
		ks = s
	}
	if !cfg.Blobs.Use() {
		return blob.OpenSealed(ctx, dir, ks)
	}
	c := cfg.Blobs
	c.Prefix = workspace + "/"
	c.Transport = metrics.Calls("bucket", nil)
	return blob.OpenS3(ctx, dir, c, ks)
}

// compact shrinks the broker's own streams' old events (the Inbox, your computers) to what they fold to.
func (s *Server) compact(ctx context.Context) {
	if n, err := s.log.Compact(ctx, time.Now().Add(-s.cfg.Retention)); err != nil {
		s.logger.Error("compact events", "err", err)
	} else if n > 0 {
		s.logger.Info("compacted events", "rows", n)
	}
}
