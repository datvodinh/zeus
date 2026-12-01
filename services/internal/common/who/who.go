// Package who is the signed-in person a request comes from.
package who

// Identity is the signed-in user.
type Identity struct {
	UserID string
	Name   string
	// Workspace is the workspace the user signs in to (on the broker; a computer serves one workspace).
	Workspace string
	// Session is the web session's token hash, for step-up checks.
	Session []byte
}
