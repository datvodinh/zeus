// Package keystore keeps the machine key and the box key: in DPAPI on Windows, in files readable by their owner only
// (0600) on macOS and Linux. A key that exists is never made again.
package keystore
