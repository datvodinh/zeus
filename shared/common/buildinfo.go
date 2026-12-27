package common

// Version is set at build time with -ldflags "-X example.com/app/shared/common.Version=...".
var Version = "dev"

// ReleaseKey is the base64 ed25519 public key daemon releases are signed with, set at build time the same way
// (...common.ReleaseKey=...). A daemon pins it when it is installed; empty leaves self-update off.
var ReleaseKey = ""

// ReleaseURL is where a released broker gets the signed daemons of its own version, with {version} in it, set at build
// time the same way (...common.ReleaseURL=...). Empty leaves the broker with its downloads folder alone.
var ReleaseURL = ""
