package workplace

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"net/http"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
	"time"

	"pgregory.net/rapid"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/checkpoint"
	"example.com/app/worker/daemon/link/linktest"
)

// Bug: a connection that broke once while a thread's saved work was on its way made the thread begin without it.
// Property: wherever and however often it breaks, and whoever on the way does not answer, the folder gets all of it.
func TestPropSavedWorkArrivesWhole(t *testing.T) {
	t.Parallel()
	first := t.TempDir()
	noise := make([]byte, 200_000)
	_, _ = rand.Read(noise)
	write(t, filepath.Join(first, "deep", "work.bin"), string(noise))
	var archive bytes.Buffer
	if _, err := checkpoint.Save(first, "t1", "", 7, checkpoint.Scanner{}, &archive); err != nil {
		t.Fatal(err)
	}
	const noAnswer = -1
	var mu sync.Mutex
	var trouble []int // for each try: a status, or after how many bytes it breaks
	b := &linktest.Broker{HTTP: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		now := archive.Len()
		if len(trouble) > 0 {
			now, trouble = trouble[0], trouble[1:]
		}
		mu.Unlock()
		switch {
		case now == noAnswer:
			panic(http.ErrAbortHandler)
		case now < 0:
			http.Error(w, "not now", -now)
			return
		}
		w.Header().Set("Content-Length", strconv.Itoa(archive.Len()))
		_, _ = w.Write(archive.Bytes()[:now])
		if now < archive.Len() {
			_ = http.NewResponseController(w).Flush()
			panic(http.ErrAbortHandler)
		}
	})}
	places, n := newPlaces(t, b, Config{Beat: time.Millisecond}), 0
	rapid.Check(t, func(rt *rapid.T) {
		all := rapid.SliceOfN(rapid.OneOf(
			rapid.IntRange(0, archive.Len()-1), rapid.SampledFrom([]int{noAnswer, -http.StatusInternalServerError, -http.StatusBadGateway, -http.StatusServiceUnavailable, -http.StatusGatewayTimeout}),
		), 0, 6).Draw(rt, "what goes wrong")
		mu.Lock()
		trouble = all
		mu.Unlock()
		n++
		a := assigned(fmt.Sprintf("r%d", n), "codex")
		a.Checkpoint = &pb.Checkpoint{Id: "ck1"}
		p := places.Open(a, Stream{There: here})
		dir, err := p.workdir(t.Context())
		if err != nil || p.RestoreError() != "" {
			rt.Fatalf("the saved work is given up: %v %s", err, p.RestoreError())
		}
		if read(t, filepath.Join(dir, "deep", "work.bin")) != string(noise) {
			rt.Fatal("the folder has other work")
		}
	})
}
