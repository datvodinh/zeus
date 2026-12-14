// Command media is the media process: computers' QUIC links in, their video and sound out to viewers over WebRTC,
// with an embedded TURN server, driven by the broker over an internal API on the stack's network. The stack runs
// the same code as `broker media`, from the broker's image.
package main

import (
	"fmt"
	"os"

	"example.com/app/broker/pkg/media"
)

func main() {
	if err := media.Main(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "media:", err)
		os.Exit(1)
	}
}
