package media

import "github.com/quic-go/quic-go"

// The reasons the media process closes a computer's link, as QUIC application error codes.
const (
	codeClosed   quic.ApplicationErrorCode = 0
	codeRefused  quic.ApplicationErrorCode = 1
	codeReplaced quic.ApplicationErrorCode = 2
	codeBehind   quic.ApplicationErrorCode = 3
)
