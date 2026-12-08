package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// loadEnvFile sets the variables of a KEY=VALUE file that the environment leaves unset or empty. The broker's
// image has no shell to source one, and this is how the secrets an OpenBao Agent wrote out reach it. Blank lines
// and lines starting with # are skipped; a value is taken as it is, to the end of the line, with no quoting.
func loadEnvFile(path string) error {
	if path == "" {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("env file: %w", err)
	}
	defer func() { _ = f.Close() }()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64<<10), 1<<20)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if k = strings.TrimSpace(k); !ok || k == "" {
			// Never the line itself: it may hold a secret.
			return fmt.Errorf("env file %s: line %d is not KEY=VALUE", path, n)
		}
		if os.Getenv(k) != "" {
			continue
		}
		if err := os.Setenv(k, v); err != nil {
			return fmt.Errorf("env file %s: line %d: %w", path, n, err)
		}
	}
	return sc.Err()
}
