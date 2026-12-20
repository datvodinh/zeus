package stack

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"testing"
	"time"
)

// Media is a media process beside a test's broker, on loopback, reading the broker's data folder for each
// workspace's CA and its own certificate, as the stack's media service does.
type Media struct {
	t                         testing.TB
	API, Token                string
	computers, webrtc, turnAt int
}

// StartMedia runs a media process for a broker that will use dataDir (Options.DataDir); give the broker its
// BrokerArgs.
func StartMedia(t testing.TB, dataDir string) *Media {
	t.Helper()
	m := &Media{t: t, Token: "media-token", computers: FreePort(t), webrtc: FreePort(t), turnAt: FreePort(t)}
	api := FreePort(t)
	m.API = fmt.Sprintf("http://127.0.0.1:%d", api)
	at := func(p int) string { return "127.0.0.1:" + strconv.Itoa(p) }
	Start(t, "media", Bin(t, "media"), []string{"MEDIA_API_TOKEN=" + m.Token},
		"-data", dataDir, "-public-ip", "127.0.0.1", "-computers", at(m.computers), "-webrtc", at(m.webrtc),
		"-turn", at(m.turnAt), "-api", at(api))
	Eventually(t, 30*time.Second, "media health", func() bool {
		code, _ := m.get("/v1/health", nil)
		return code == http.StatusNoContent
	})
	return m
}

// BrokerArgs are the broker's flags for reaching this media process.
func (m *Media) BrokerArgs() []string {
	return []string{
		"-media-api", m.API, "-media-token", m.Token, "-media-host", "127.0.0.1",
		"-media-computers-port", strconv.Itoa(m.computers), "-media-turn-port", strconv.Itoa(m.turnAt),
	}
}

// MediaSession is a session as the media process holds it.
type MediaSession struct {
	Computer bool `json:"computer"`
	Viewers  int  `json:"viewers"`
	Frames   int  `json:"frames"`
}

// Session reads a session from the media process; nil when it has none by that id.
func (m *Media) Session(id string) *MediaSession {
	m.t.Helper()
	var s MediaSession
	code, err := m.get("/v1/sessions/"+id, &s)
	switch {
	case code == http.StatusNotFound:
		return nil
	case err != nil || code != http.StatusOK:
		m.t.Fatalf("media session %s: %d %v", id, code, err)
	}
	return &s
}

func (m *Media) get(path string, v any) (int, error) {
	req, err := http.NewRequest(http.MethodGet, m.API+path, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Authorization", "Bearer "+m.Token)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer func() { _ = res.Body.Close() }()
	if v != nil && res.StatusCode == http.StatusOK {
		return res.StatusCode, json.NewDecoder(res.Body).Decode(v)
	}
	return res.StatusCode, nil
}
