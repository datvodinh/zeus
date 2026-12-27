package remote

import (
	"bufio"
	"crypto/tls"
	"os"
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"

	"example.com/app/shared/media"
)

const (
	fakeEnv      = "REMOTE_FAKE_HELPER"
	fakeInputEnv = "REMOTE_FAKE_INPUT"
	fakeExitEnv  = "REMOTE_FAKE_EXIT_AFTER"
	// fakeStoppedEnv names a file the fake writes when it is told to stop rather than killed.
	fakeStoppedEnv = "REMOTE_FAKE_STOPPED"
)

func TestMain(m *testing.M) {
	if os.Getenv(fakeEnv) != "" {
		os.Exit(fakeHelper())
	}
	os.Exit(m.Run())
}

// fakeHelper plays the capture helper: a still at start and every 50 ms, video and sound every 10 ms while the video is on (a
// keyframe first, on an ask, and every 30th), and every input record written to the file fakeInputEnv names.
func fakeHelper() int {
	out := bufio.NewWriter(os.Stdout)
	var mu sync.Mutex
	write := func(r media.Record) {
		mu.Lock()
		defer mu.Unlock()
		_ = media.Write(out, r)
		_ = out.Flush()
	}
	still := func() {
		write(media.Record{Kind: media.KindStill, Still: media.Still{Width: 2, Height: 1, JPEG: []byte{0xFF, 0xD8}}})
	}
	still()
	go func() {
		for range time.Tick(50 * time.Millisecond) {
			still()
		}
	}()
	var on, ask bool
	var state sync.Mutex
	go func() {
		rd := media.NewReader(os.Stdin)
		for {
			r, err := rd.Next()
			if err != nil {
				if f := os.Getenv(fakeStoppedEnv); f != "" {
					_ = os.WriteFile(f, nil, 0o600)
				}
				os.Exit(0)
			}
			state.Lock()
			switch {
			case r.Kind == media.KindControl && r.Control.Op == media.OpVideoStart:
				on, ask = true, true
			case r.Kind == media.KindControl && r.Control.Op == media.OpVideoStop:
				on = false
			case r.Kind == media.KindControl && r.Control.Op == media.OpKeyframe:
				ask = true
			case r.Kind == media.KindInput:
				if f, err := os.OpenFile(os.Getenv(fakeInputEnv), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600); err == nil {
					line := strconv.Itoa(int(r.Input.X))
					if r.Input.Op == media.InputReleaseAll {
						line = "release"
					}
					_, _ = f.WriteString(line + "\n")
					_ = f.Close()
				}
			}
			state.Unlock()
		}
	}()
	codec := os.Args[slices.Index(os.Args, "-codec")+1]
	exitAfter, _ := strconv.Atoi(os.Getenv(fakeExitEnv))
	var index uint64
	for range time.Tick(10 * time.Millisecond) {
		state.Lock()
		send, key := on, ask || index%30 == 29
		if send {
			ask = false
		}
		state.Unlock()
		if !send {
			continue
		}
		index++
		f := media.Frame{Index: index, Duration: 1500, Payload: []byte(codec)}
		if key {
			f.Flags = media.FlagKeyframe
		}
		write(media.Record{Kind: media.KindVideo, Frame: f})
		write(media.Record{Kind: media.KindAudio, Frame: media.Frame{Index: index, Duration: 480, Payload: []byte("opus")}})
		if exitAfter > 0 && int(index) >= exitAfter {
			return 7
		}
	}
	return 0
}

func testConfig(t *testing.T, p *pki, onStill func(media.Still)) Config {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return Config{
		Helper: self, Sunshine: "unused", MinBackoff: 10 * time.Millisecond,
		TLS: func() (*tls.Config, error) { return p.clientTLS(), nil }, OnStill: onStill,
	}
}
