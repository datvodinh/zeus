package remote

import (
	"context"

	"example.com/app/shared/common/wire"
)

// bucket answers a project's computer that has the broker write its project's assets: no computer's keys write them.
func (s *Server) bucket(ctx context.Context, method string, a *in) (any, error) {
	if s.Bucket == nil {
		return nil, wire.Errf("unavailable", "this broker keeps no bucket")
	}
	host := Host(ctx)
	if host == "" {
		return nil, wire.Errf("forbidden", "the projects' assets are written only for a computer that holds the project")
	}
	switch method {
	case "bucket.promote":
		if project, key, p, sum := a.str(), a.str(), a.str(), a.str(); a.err == nil {
			return s.Bucket.Promote(ctx, host, project, key, p, sum)
		}
	case "bucket.remove":
		if project, p := a.str(), a.str(); a.err == nil {
			return nil, s.Bucket.Remove(ctx, host, project, p)
		}
	case "bucket.unstage":
		if key := a.str(); a.err == nil {
			return nil, s.Bucket.Unstage(ctx, host, key)
		}
	}
	return nil, a.err
}

// PromoteAsset has the broker copy the staged file key to p of project, checked against sum.
func (c *Client) PromoteAsset(ctx context.Context, project, key, p, sum string) (int64, error) {
	var n int64
	err := c.do(ctx, "bucket.promote", &n, project, key, p, sum)
	return n, err
}

// RemoveAsset has the broker delete p of project.
func (c *Client) RemoveAsset(ctx context.Context, project, p string) error {
	return c.do(ctx, "bucket.remove", nil, project, p)
}

// Unstage has the broker delete a staged file.
func (c *Client) Unstage(ctx context.Context, key string) error {
	return c.do(ctx, "bucket.unstage", nil, key)
}
