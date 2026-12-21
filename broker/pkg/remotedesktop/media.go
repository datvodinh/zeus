package remotedesktop

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"example.com/app/shared/common/wire"
)

// Media is how the broker reaches the media process: its internal API on the stack's network
// (proto/openapi/media.yaml), and the public host computers and apps reach it on.
type Media struct {
	API, Token              string
	Host                    string
	ComputersPort, TURNPort int
}

func (m Media) on() bool { return m.API != "" && m.Host != "" }

// computers is the address a computer dials over QUIC; turn the TURN server an app is given.
func (m Media) computers() string { return net.JoinHostPort(m.Host, strconv.Itoa(m.ComputersPort)) }

func (m Media) turn() string { return "turn:" + net.JoinHostPort(m.Host, strconv.Itoa(m.TURNPort)) }

var errNoMedia = &wire.Error{Code: "unavailable", Message: "This broker runs no media process for the remote desktop (REMOTE_DESKTOP in its .env)", Reason: "media"}

var mediaClient = &http.Client{Timeout: 15 * time.Second}

// call sends one request to the media process's API and reads its JSON answer into out. An answer it gives is
// its status; one it does not give is the media process being away.
func (m Media) call(ctx context.Context, method string, path []string, in, out any) (int, error) {
	var u strings.Builder
	u.WriteString(m.API + "/v1")
	for _, p := range path {
		u.WriteString("/" + url.PathEscape(p))
	}
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return 0, err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, u.String(), body)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Authorization", "Bearer "+m.Token)
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := mediaClient.Do(req)
	if err != nil {
		return 0, errNoMedia
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode/100 != 2 {
		b, _ := io.ReadAll(io.LimitReader(res.Body, 1024))
		return res.StatusCode, fmt.Errorf("media process: %s %s: %s", method, path[0], bytes.TrimSpace(b))
	}
	if out != nil {
		return res.StatusCode, json.NewDecoder(res.Body).Decode(out)
	}
	return res.StatusCode, nil
}

func randomID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
