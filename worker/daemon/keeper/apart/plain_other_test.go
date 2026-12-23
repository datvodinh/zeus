//go:build !linux

package apart

func without(string) {}

func scopes() bool { return false }
