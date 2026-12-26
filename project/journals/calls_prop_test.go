//go:build integration

package journals

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"pgregory.net/rapid"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// office is a project's side that carries out calls, and is killed and started again.
type office struct {
	*rapid.T
	pool  *pgxpool.Pool
	agent string
	s     *Service
	run   string
	n     uint64
	ended uint64
	waits []string
	wg    sync.WaitGroup

	// life ends when the project's side is killed.
	life context.Context
	kill context.CancelFunc

	mu      sync.Mutex
	done    map[string]int
	heard   map[string][]string // what each call was answered with
	refused map[string]int
	// over calls were carried out, and the host heard told times of one.
	over, told int
}

func (o *office) Answered(_ context.Context, agent string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if agent == o.agent {
		o.told++
	}
}

func (o *office) start() {
	if o.kill != nil {
		o.kill()
	}
	o.life, o.kill = context.WithCancel(bg)
	o.s = service(o.pool, o)
	way := time.Duration(rapid.SampledFrom([]int{0, 5}).Draw(o.T, "way")) * time.Millisecond
	o.s.q = store.New(mortal{o.pool, o.life, way})
}

// mortal are the records as a project's side has them until it is killed: whatever it was about to do then, it does not. What
// came of a call is on its way there for a while, and arrives also when its sender is killed meanwhile.
type mortal struct {
	store.DBTX
	life context.Context
	way  time.Duration
}

func (m mortal) alive(sql string) store.DBTX {
	if m.life.Err() != nil {
		runtime.Goexit()
	}
	if strings.Contains(sql, "SET answer") {
		time.Sleep(m.way)
	}
	return m.DBTX
}

func (m mortal) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	return m.alive(sql).Exec(ctx, sql, args...)
}

func (m mortal) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	return m.alive(sql).QueryRow(ctx, sql, args...)
}

// rest waits until no call is carried out any more, also for those who stopped waiting.
func (o *office) rest() {
	for busy := true; busy; time.Sleep(100 * time.Microsecond) {
		o.s.mu.Lock()
		busy = len(o.s.works) > 0
		o.s.mu.Unlock()
	}
}

func (o *office) give() {
	o.run = fmt.Sprintf("r%x", rand.Uint32())
	err := pgx.BeginFunc(bg, o.pool, func(tx pgx.Tx) error {
		q := store.New(tx)
		if _, err := Open(bg, q, "p1", o.agent); err != nil {
			return err
		}
		return Give(bg, q, o.agent, o.run)
	})
	if err != nil {
		o.Fatal(err)
	}
	o.s.Changed(o.agent)
}

func (o *office) write(l *pb.AgentLine) {
	j, err := o.s.Read(bg, o.agent)
	if err != nil {
		o.Fatal(err)
	}
	l.N, l.Run = j.N+1, o.run
	if err := o.s.Store(bg, j, []*pb.AgentLine{l}, "thread:"+o.agent, nil, nil); err != nil {
		o.Fatal(err)
	}
	o.n = l.N
}

// ask sends a call, which its line shows sooner or later, and may stop waiting for its answer.
func (o *office) ask(id string, line uint64, wait time.Duration) {
	s, run, life := o.s, o.run, o.life
	ctx, cancel := context.WithTimeout(life, wait)
	work := time.Duration(rapid.IntRange(0, 4).Draw(o.T, "work")) * time.Millisecond
	fails := rapid.Bool().Draw(o.T, "fails")
	o.wg.Go(func() {
		defer cancel()
		res, err := s.Call(ctx, o.agent, run, id, line, func(ctx context.Context, again bool) (string, error) {
			if again {
				return "", ErrUnknown
			}
			if life.Err() != nil {
				runtime.Goexit()
			}
			o.mu.Lock()
			o.done[id]++
			nth := o.done[id]
			o.mu.Unlock()
			select {
			case <-life.Done():
				runtime.Goexit()
			case <-time.After(work):
			}
			if ctx.Err() != nil {
				o.Errorf("%s was cut short", id)
			}
			o.mu.Lock()
			o.over++
			o.mu.Unlock()
			if fails {
				return "", fmt.Errorf("no: %s, %d", id, nth)
			}
			return fmt.Sprintf(`"%s, %d"`, id, nth), nil
		})
		if life.Err() != nil {
			return
		}
		o.mu.Lock()
		defer o.mu.Unlock()
		we := &wire.Error{}
		switch {
		case err == nil:
			o.heard[id] = append(o.heard[id], res.ResultJson+res.Refused)
		case errors.As(err, &we) && we.Code == "conflict":
			o.refused[id]++
		case ctx.Err() == nil:
			o.Errorf("call %s: %v", id, err)
		}
	})
}

// Property: however often a call is sent, whoever stops waiting and however often the project's side is killed, the call
// is carried out at most once and never cut short, all who hear of it hear the same, and it is not done before its line
// is there, nor for a run that has the agent no longer or in a turn that is over.
func TestACallIsCarriedOutOnce(t *testing.T) {
	pool := records(t)
	rapid.Check(t, func(rt *rapid.T) {
		o := &office{T: rt, pool: pool, agent: fmt.Sprintf("t%x", rand.Uint64()), done: map[string]int{}, heard: map[string][]string{}, refused: map[string]int{}}
		o.start()
		o.give()
		type call struct {
			id   string
			line uint64
		}
		var calls []call
		got := map[string]bool{}
		wanted := func(c call) bool { return c.line > o.ended || slices.Contains(o.waits, c.id) }
		for range rapid.IntRange(1, 20).Draw(rt, "steps") {
			switch rapid.SampledFrom([]string{"call", "ask", "ask", "ask", "kill", "give", "ask and give", "got", "end"}).Draw(rt, "step") {
			case "call":
				c := call{fmt.Sprintf("c%d", len(calls)), o.n + 1}
				calls = append(calls, c)
				o.ask(c.id, c.line, time.Minute)
				time.Sleep(time.Duration(rapid.IntRange(0, 2).Draw(rt, "late")) * time.Millisecond)
				o.mu.Lock()
				if o.done[c.id] > 0 {
					rt.Fatalf("%s is carried out and the journal does not have it", c.id)
				}
				o.mu.Unlock()
				o.write(&pb.AgentLine{})
				if rapid.Bool().Draw(rt, "kill") {
					time.Sleep(time.Duration(rapid.IntRange(0, 8).Draw(rt, "soon")) * time.Millisecond)
					o.start()
					o.ask(c.id, c.line, time.Minute)
				}
			case "ask":
				if len(calls) == 0 {
					continue
				}
				c := rapid.SampledFrom(calls).Draw(rt, "call")
				o.ask(c.id, c.line, time.Duration(rapid.SampledFrom([]int{1, 3, 60000}).Draw(rt, "wait"))*time.Millisecond)
			case "kill":
				o.start()
			case "give":
				o.give()
			case "ask and give":
				// The one who asked first has the agent no longer before the call is begun.
				if len(calls) > 0 {
					c := calls[len(calls)-1]
					o.ask(c.id, c.line, time.Minute)
					time.Sleep(time.Duration(rapid.IntRange(0, 10).Draw(rt, "soon")) * 100 * time.Microsecond)
					o.give()
					o.ask(c.id, c.line, time.Minute)
				}
			case "got":
				o.mu.Lock()
				k := slices.IndexFunc(calls, func(c call) bool { return wanted(c) && !got[c.id] && len(o.heard[c.id]) > 0 })
				o.mu.Unlock()
				if k >= 0 {
					got[calls[k].id] = true
					o.write(&pb.AgentLine{Got: calls[k].id})
				}
			case "end":
				var waits []string
				for _, c := range calls {
					if rapid.Bool().Draw(rt, "waits") && wanted(c) && !got[c.id] {
						waits = append(waits, c.id)
					}
				}
				o.write(&pb.AgentLine{Over: &pb.AgentTurnOver{Waits: waits}})
				o.ended, o.waits = o.n, waits
			}
		}
		// Everybody asks once more, and hears what there is to hear.
		o.wg.Wait()
		o.rest()
		done, refused := maps.Clone(o.done), maps.Clone(o.refused)
		for _, c := range calls {
			o.ask(c.id, c.line, time.Minute)
			we := &wire.Error{}
			if _, err := o.s.Call(bg, o.agent, "older", c.id, c.line, nil); !errors.As(err, &we) || we.Code != "conflict" {
				rt.Fatalf("%s, of a run that has the agent no longer: %v", c.id, err)
			}
		}
		o.wg.Wait()
		for range 1000 {
			o.mu.Lock()
			told := o.told >= o.over
			o.mu.Unlock()
			if told {
				break
			}
			time.Sleep(time.Millisecond)
		}
		o.mu.Lock()
		defer o.mu.Unlock()
		if o.told < o.over {
			rt.Fatalf("%d calls are over, and the host heard of %d", o.over, o.told)
		}
		for _, c := range calls {
			if o.done[c.id] > 1 {
				rt.Fatalf("%s is carried out %d times", c.id, o.done[c.id])
			}
			if h := slices.Compact(slices.Clone(o.heard[c.id])); len(h) > 1 {
				rt.Fatalf("%s is answered with %q", c.id, h)
			}
			if wanted(c) {
				if len(o.heard[c.id]) == 0 {
					rt.Fatalf("%s is never answered", c.id)
				}
			} else if o.done[c.id] != done[c.id] || o.refused[c.id] != refused[c.id]+1 {
				rt.Fatalf("%s is carried out for nobody", c.id)
			}
		}
		news := slices.ContainsFunc(calls, func(c call) bool { return wanted(c) && !got[c.id] })
		if waits, err := o.s.q.AnswerWaits(bg, o.agent); err != nil || waits != news {
			rt.Fatalf("an answer waits for the agent: %v, %v, want %v", waits, err, news)
		}
	})
}
