package daemon

import (
	"context"
	"path/filepath"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/bucket"
)

// newMount is the mount of the workspace's assets: <state>/assets, with this worker's own keys kept beside it.
func (d *Daemon) newMount() *bucket.Mount {
	bin := d.cfg.RcloneDir
	if bin == "" {
		bin = filepath.Join(d.st.Dir, "bin")
	}
	return &bucket.Mount{
		Dir: filepath.Join(d.st.Dir, "assets"), Bin: bin, Keys: filepath.Join(d.st.Dir, "bucket.json"),
		Rclone: d.cfg.Rclone, Log: d.log,
		Ask: func(ctx context.Context) (*pb.BucketAccess, error) {
			res, err := d.Call(ctx, &pb.Request{Params: &pb.Request_BucketAccessGet{BucketAccessGet: &pb.BucketAccessGet{}}})
			return res.GetBucketAccess(), err
		},
	}
}

// assetsFolder is a project's folder in the mount, or "" while the bucket is not mounted.
func (d *Daemon) assetsFolder(project string) string {
	if !d.mount.Up() {
		return ""
	}
	return d.mount.Project(project)
}
