// Package bucket gives each worker keys of its own through the S3 server's IAM API (D18), which read the workspace's
// assets and write only its staging folder; a bucket with no IAM API takes one key the owner gives every worker. The
// broker alone writes the assets (writes.go), for the computer that holds each project.
package bucket

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"

	"example.com/app/project/assets"
	"example.com/app/shared/common/bucketpath"
	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

// Config is the broker's bucket and how workers reach it.
type Config struct {
	// Endpoint is where the broker reaches the S3 server; Public where workers do (Endpoint when empty).
	Endpoint, Public, Bucket, Region string
	// AccessKey and SecretKey are the broker's: they make the workers' users.
	AccessKey, SecretKey string
	// IAM is the IAM API's address: Endpoint when empty, which is where SeaweedFS serves it.
	IAM string
	// WorkerKey, when set, is the one key every worker gets, and no user is made.
	WorkerKey Key
}

// iamMu takes one change of users at a time, across workspaces: SeaweedFS keeps them in one file, and two changes
// at once lose one of them.
var iamMu sync.Mutex

// Service answers a worker's ask for its keys and takes them back when it is removed, and writes the assets for
// the computer that holds each project.
type Service struct {
	cfg       Config
	workspace string
	iam       *IAM
	// dropped are the removed workers whose users are gone.
	dropped map[string]bool
	log     *slog.Logger
	// store writes with the broker's own keys; holds says which computer holds a project (Writer).
	store *assets.Store
	holds func(ctx context.Context, host, project string) bool
	audit func(ctx context.Context, actor, action string, detail any)
}

// New is the service for one workspace; with no bucket it gives no keys.
func New(cfg Config, workspace string, log *slog.Logger) *Service {
	s := &Service{cfg: cfg, workspace: workspace, dropped: map[string]bool{}, log: log}
	if cfg.Endpoint != "" && cfg.WorkerKey.AccessKey == "" {
		ep := cfg.IAM
		if ep == "" {
			ep = cfg.Endpoint
		}
		s.iam = &IAM{Endpoint: ep, AccessKey: cfg.AccessKey, SecretKey: cfg.SecretKey}
	}
	return s
}

// Prefix is the workspace's assets folder in the bucket: a project's assets are <Prefix><project>/.
func (s *Service) Prefix() string { return bucketpath.Assets(s.workspace) }

// user is the IAM user of a worker.
func user(machine string) string { return "worker-" + machine }

// Access is a worker's keys: a new access key for its user each time it asks, the old ones deleted, so a worker
// that lost its keys asks again and the keys it had stop working.
func (s *Service) Access(ctx context.Context, machine string) (*pb.BucketAccess, error) {
	if s.cfg.Endpoint == "" || s.cfg.Bucket == "" {
		return nil, wire.Errf("unavailable", "this broker keeps no bucket: start it with -s3 and -s3-bucket")
	}
	key := s.cfg.WorkerKey
	if key.AccessKey == "" {
		iamMu.Lock()
		defer iamMu.Unlock()
		delete(s.dropped, machine) // it may be removed at this moment
		if err := s.iam.Revoke(ctx, user(machine)); err != nil {
			return nil, unavailable(err)
		}
		k, err := s.iam.Mint(ctx, user(machine), Policy(s.cfg.Bucket, s.workspace, machine))
		if err != nil {
			return nil, unavailable(err)
		}
		key = k
	}
	ep := s.cfg.Public
	if ep == "" {
		ep = s.cfg.Endpoint
	}
	region := s.cfg.Region
	if region == "" {
		region = "us-east-1"
	}
	return &pb.BucketAccess{
		Endpoint: ep, Bucket: s.cfg.Bucket, Region: region, Prefix: s.Prefix(),
		AccessKey: key.AccessKey, SecretKey: key.SecretKey, Shared: s.cfg.WorkerKey.AccessKey != "",
	}, nil
}

// Refresh puts this version's policy on the user of each of machines that has one, so keys made before stop
// writing the assets. A shared key is the owner's to scope.
func (s *Service) Refresh(ctx context.Context, machines []string) {
	if s.iam == nil || s.cfg.Bucket == "" {
		return
	}
	iamMu.Lock()
	defer iamMu.Unlock()
	for _, m := range machines {
		if err := s.iam.Put(ctx, user(m), Policy(s.cfg.Bucket, s.workspace, m)); err != nil {
			s.log.Warn("a worker's bucket policy is not refreshed", "machine", m, "err", err)
		}
	}
}

// Drop deletes the users of removed workers with their keys. One that the S3 server did not delete is tried again the next
// time. A shared key is the owner's to rotate.
func (s *Service) Drop(ctx context.Context, removed []string) {
	if s.iam == nil {
		return
	}
	iamMu.Lock()
	defer iamMu.Unlock()
	for _, m := range removed {
		if s.dropped[m] {
			continue
		}
		if err := s.iam.Revoke(ctx, user(m)); err != nil {
			s.log.Warn("a removed worker's bucket keys are not deleted yet", "machine", m, "err", err)
			continue
		}
		s.dropped[m] = true
	}
}

func unavailable(err error) error {
	var e *IAMError
	if errors.As(err, &e) && e.Code == "AccessDenied" && strings.Contains(e.Message, "disabled") {
		return wire.Errf("unavailable", "the S3 server makes no users (%s): give workers one key with BROKER_S3_WORKER_ACCESS_KEY", e.Message)
	}
	return wire.Errf("unavailable", "the bucket's keys for this worker: %v", err)
}
