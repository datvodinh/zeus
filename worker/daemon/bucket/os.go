package bucket

import "runtime"

// goos is the OS the mount runs on; a variable so a test can name another.
var goos = func() string { return runtime.GOOS }
