package settings

import "io/fs"

// ownedByUs is not known on Windows: a folder's owner there is often a group.
func ownedByUs(fs.FileInfo) bool { return true }
