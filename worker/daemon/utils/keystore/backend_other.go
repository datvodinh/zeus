//go:build !windows

package keystore

// osBackend: macOS keeps the files until a Developer ID-signed daemon can hold a Keychain item across updates
// (spike S1), and Linux keeps them because a server running the daemon has no unlocked Secret Service.
func osBackend(string) Backend { return nil }
