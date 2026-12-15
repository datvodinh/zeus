// Package bucket gives each worker its own keys to the workspace's assets in the broker's S3 bucket (D18): a user a
// worker made through the S3 server's IAM API, opening <workspace>/assets/ and nothing else, deleted when the
// worker is removed. A bucket with no IAM API uses one key the owner gives every worker instead.
package bucket

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"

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

// Service answers a worker's ask for its keys and takes them back when it is removed.
type Service struct {
	cfg       Config
	workspace string
	iam       *IAM
	log       *slog.Logger
}

// New is the service for one workspace; with no bucket it gives no keys.
func New(cfg Config, workspace string, log *slog.Logger) *Service {
	s := &Service{cfg: cfg, workspace: workspace, log: log}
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
func (s *Service) Prefix() string { return s.workspace + "/assets/" }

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
		if err := s.iam.Revoke(ctx, user(machine)); err != nil {
			return nil, unavailable(err)
		}
		k, err := s.iam.Mint(ctx, user(machine), Policy(s.cfg.Bucket, s.Prefix()))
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

// Revoke deletes a removed worker's user and its keys. A shared key is the owner's to rotate.
func (s *Service) Revoke(ctx context.Context, machine string) {
	if s.iam == nil {
		return
	}
	iamMu.Lock()
	defer iamMu.Unlock()
	if err := s.iam.Revoke(ctx, user(machine)); err != nil {
		s.log.Warn("a removed worker's bucket keys are not deleted", "machine", machine, "err", err)
	}
}

func unavailable(err error) error {
	var e *IAMError
	if errors.As(err, &e) && e.Code == "AccessDenied" && strings.Contains(e.Message, "disabled") {
		return wire.Errf("unavailable", "the S3 server makes no users (%s): give workers one key with BROKER_S3_WORKER_ACCESS_KEY", e.Message)
	}
	return wire.Errf("unavailable", "the bucket's keys for this worker: %v", err)
}
