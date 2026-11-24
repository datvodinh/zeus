package common

// Version is set at build time with -ldflags "-X example.com/app/services/internal/common.Version=...".
var Version = "dev"

// ReleaseKey is the base64 ed25519 public key daemon releases are signed with, set at build time the same way
// (...common.ReleaseKey=...). A daemon pins it when it is installed; empty leaves self-update off.
var ReleaseKey = ""
