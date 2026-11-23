package broker

import (
	"net/http"
)

// installScript is the one-liner the pairing screen shows next to the setup code.
func (s *Server) installScript(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/x-shellscript")
	_, _ = w.Write([]byte(`#!/bin/sh
# Installs the daemon for this machine's OS and pairs it: curl -fsSL <app>/v1/install.sh | sh -s -- <setup command>
set -eu
echo "Download the daemon for $(uname -s)/$(uname -m) from your release page, then run the pairing command shown in the app."
`))
}
