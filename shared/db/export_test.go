package db

import "io/fs"

// UseSource reads the sets from f until the returned func puts Migrations back. Tests that call it do not run in
// parallel.
func UseSource(f fs.FS) func() {
	source = f
	return func() { source = Migrations }
}
