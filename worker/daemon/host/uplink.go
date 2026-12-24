package host

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"strings"
	"time"

	"google.golang.org/protobuf/encoding/protodelim"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"

	"example.com/app/project/chat"
	"example.com/app/project/side"
	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/common/who"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam/remote"
)

// Caller sends a request to the broker on the daemon's connection, waiting for one when the broker is away.
type Caller func(ctx context.Context, req *pb.Request) (*pb.Response, error)

// uplink makes this computer's end of the tunnel to the broker.
func (s *Service) uplink(call Caller) *tunnel.Tunnel {
	return tunnel.New(func(ctx context.Context, f *pb.HostFrame) error {
		_, err := call(ctx, &pb.Request{Params: &pb.Request_HostFrame{HostFrame: f}})
		return err
	}, s.serve, 0)
}

// Hello tells the broker this computer's project side runs, once it does: the broker answers with the mirror. The
// daemon calls it each time it connects, and Open when the project side starts.
func (s *Service) Hello(ctx context.Context) {
	s.mu.Lock()
	sd, schema := s.side, s.schema
	s.mu.Unlock()
	if sd == nil {
		return
	}
	// Until the mirror that answers this hello, a project here may be one its standby took over: the broker has it
	// set aside first, and the writer must not commit or watch it before.
	sd.State.Pause()
	s.announce.Store(true)
	// What the last session left half answered is given up: the broker that asked is not waiting any more.
	s.mu.Lock()
	for id, p := range s.passing {
		p.cancel()
		_ = p.in.CloseWithError(io.ErrClosedPipe)
		delete(s.passing, id)
	}
	s.mu.Unlock()
	// So is a project that was on its way here: the broker starts it again.
	s.moveMu.Lock()
	s.moveDrop()
	s.outDrop()
	s.moveMu.Unlock()
	st, _ := structpb.NewStruct(map[string]any{"schema": float64(schema)})
	body, _ := proto.Marshal(st)
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	if _, err := s.tun.Call(ctx, &pb.HostFrame{Kind: tunnel.KindHello, Body: body}); err != nil {
		s.log.Warn("hello to the broker", "err", err)
	}
}

// Got takes a frame the broker sent this computer.
func (s *Service) Got(ctx context.Context, f *pb.HostFrame) { s.tun.Got(ctx, f) }

var errNotRunning = &wire.Error{Code: "unavailable", Message: "this computer's project side is not running", Reason: "away"}

// running is the project side, or errNotRunning.
func (s *Service) running() (*side.Side, error) {
	if sd := s.Side(); sd != nil {
		return sd, nil
	}
	return nil, errNotRunning
}

// Request answers an app's request about a project whose records are here; the broker passed it on.
func (s *Service) Request(ctx context.Context, id who.Identity, req *pb.Request) (*pb.Response, error) {
	sd, err := s.running()
	if err != nil {
		return nil, err
	}
	switch req.Params.(type) {
	case *pb.Request_ScreenWatch, *pb.Request_ScreenControl, *pb.Request_ScreenInput:
		// A screen is watched by an app connection, and this computer has none.
		return nil, &wire.Error{Code: "unavailable", Message: "screens are not shown for this project yet", Reason: "away"}
	}
	res, ok, err := sd.Request(ctx, id, nil, req)
	if !ok {
		return nil, wire.Errf("bad_request", "%s is not about a project", req.Method)
	}
	if res == nil && err == nil {
		res = &pb.Response{}
	}
	return res, err
}

func (s *Service) serve(ctx context.Context, f *pb.HostFrame) ([]byte, error) {
	switch f.Kind {
	case tunnel.KindMirror:
		return nil, s.mirror(ctx, f.Body)
	case tunnel.KindMachineRequest:
		return s.fromMachine(ctx, f)
	case tunnel.KindMachineLost:
		if sd, err := s.running(); err == nil {
			sd.MachineLost(ctx, f.Machine, string(f.Body))
		}
		return nil, nil
	case tunnel.KindStreamHead:
		head, err := s.elog().Head(ctx, f.Stream)
		return []byte(strconv.FormatUint(head, 10)), err
	case tunnel.KindStreamReplay:
		return s.replay(ctx, f)
	case tunnel.KindOwns:
		return s.owns(ctx, string(f.Body))
	case tunnel.KindRunInfo:
		return s.runInfo(ctx, string(f.Body))
	case tunnel.KindAppend:
		ev := &pb.StreamEvent{}
		if sd, err := s.running(); err == nil && proto.Unmarshal(f.Body, ev) == nil {
			sd.Emit(ctx, f.Stream, ev)
		}
		return nil, nil
	case tunnel.KindWatched:
		var names []string
		if l := s.elog(); l != nil && json.Unmarshal(f.Body, &names) == nil {
			l.SetWatched(names)
		}
		return nil, nil
	case tunnel.KindSideCall:
		return s.sideCall(ctx, f.Body)
	case tunnel.KindHTTPOpen:
		return s.httpOpen(f.Body)
	case tunnel.KindHTTPWrite, tunnel.KindHTTPHead, tunnel.KindHTTPRead, tunnel.KindHTTPDrop:
		return s.httpStep(ctx, f)
	case tunnel.KindMoveBegin, tunnel.KindMoveRows, tunnel.KindMoveBlob, tunnel.KindMoveBlobEnd, tunnel.KindMoveCommit, tunnel.KindMoveAbort, tunnel.KindMoveDone:
		return s.move(ctx, f)
	case tunnel.KindMoveOutBegin, tunnel.KindMoveOutNext, tunnel.KindMoveOutEnd, tunnel.KindMoveOutAbort, tunnel.KindCopyOutBegin, tunnel.KindBackupOutBegin:
		return s.moveOut(ctx, f)
	case tunnel.KindCopyMark:
		return s.copyMark(ctx, string(f.Body))
	case tunnel.KindCopyBegin, tunnel.KindCopyPiece, tunnel.KindCopyCommit, tunnel.KindCopyAbort, tunnel.KindCopyList, tunnel.KindCopyDrop,
		tunnel.KindBackupInBegin, tunnel.KindBackupPiece:
		return s.keep(f)
	case tunnel.KindCopyTake, tunnel.KindCopyAside, tunnel.KindCopyReturn:
		return s.takeover(ctx, f)
	case tunnel.KindLateList, tunnel.KindLateHeads, tunnel.KindLateOutBegin, tunnel.KindLateOutNext, tunnel.KindLateOutEnd,
		tunnel.KindLateOutAbort, tunnel.KindLateBegin, tunnel.KindLatePiece, tunnel.KindLateCommit:
		return s.late(ctx, f)
	case tunnel.KindProjectDelete:
		return nil, s.deleteProject(ctx, string(f.Body))
	default:
		return nil, wire.Errf("bad_request", "this computer does not know %q", f.Kind)
	}
}

// fromMachine answers a request one of your computers made about work whose records are here.
func (s *Service) fromMachine(ctx context.Context, f *pb.HostFrame) ([]byte, error) {
	sd, err := s.running()
	if err != nil {
		return nil, err
	}
	d := s.online.Get(f.Machine)
	if d == nil {
		return nil, &wire.Error{Code: "unavailable", Message: "that computer is not connected", Reason: "away"}
	}
	req := &pb.Request{}
	if err := proto.Unmarshal(f.Body, req); err != nil {
		return nil, wire.Errf("bad_request", "the request does not parse")
	}
	d.Seen()
	res, ok, err := sd.FromMachine(remote.For(ctx, d.ID), d, req)
	if !ok {
		return nil, wire.Errf("forbidden", "%s is not for the project side", req.Method)
	}
	if err != nil {
		return nil, err
	}
	if res == nil {
		res = &pb.Response{}
	}
	return proto.Marshal(res)
}

func (s *Service) replay(ctx context.Context, f *pb.HostFrame) ([]byte, error) {
	var w tunnel.Window
	if err := json.Unmarshal(f.Body, &w); err != nil {
		return nil, wire.Errf("bad_request", "the window does not parse")
	}
	evs, err := s.elog().Replay(ctx, f.Stream, w.After, w.Upto)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	for _, ev := range evs {
		if _, err := protodelim.MarshalTo(&out, ev); err != nil {
			return nil, err
		}
	}
	return out.Bytes(), nil
}

func (s *Service) owns(ctx context.Context, what string) ([]byte, error) {
	kind, id, _ := strings.Cut(what, ":")
	if project := chat.ProjectOfStay(id); kind == "run" && project != "" {
		kind, id = "project", project
	}
	table, ok := tunnel.Tables[kind]
	if !ok {
		return nil, wire.Errf("bad_request", "no such kind of thing: %s", kind)
	}
	s.mu.Lock()
	pool := s.pool
	s.mu.Unlock()
	if pool == nil {
		return nil, errNotRunning
	}
	var yes bool
	// The table name is one of tunnel.Tables.
	if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM `+table+` WHERE id = $1)`, id).Scan(&yes); err != nil {
		return nil, err
	}
	if yes {
		return []byte("yes"), nil
	}
	return []byte("no"), nil
}

// link is the way to another of your computers from here: through the broker.
type link struct {
	s       *Service
	machine string
}

func (l link) Push(ctx context.Context, ev *pb.Event) error {
	body, err := proto.Marshal(ev)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	return l.s.tun.Send(ctx, &pb.HostFrame{Kind: tunnel.KindMachineEvent, Machine: l.machine, Body: body})
}

// Close does nothing: the broker holds the computer's connection.
func (link) Close(string) {}

// forward sends what the project side appends to its log to the broker, for the apps that follow those streams.
// An event that cannot be sent is dropped: it is in the log, and an app that sees the gap reads it from there.
func (s *Service) forward(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case ev := <-s.emits:
			body, err := proto.Marshal(ev)
			if err != nil {
				continue
			}
			sctx, cancel := context.WithTimeout(ctx, 15*time.Second)
			err = s.tun.Send(sctx, &pb.HostFrame{Kind: tunnel.KindEmit, Stream: ev.Stream, Body: body})
			cancel()
			if err != nil && !errors.Is(err, context.Canceled) {
				s.log.Debug("event not forwarded", "stream", ev.Stream, "err", err)
			}
		}
	}
}

// runInfo is a run the records hold, with its thread, for the broker that shows the run's screen.
func (s *Service) runInfo(ctx context.Context, id string) ([]byte, error) {
	s.mu.Lock()
	pool := s.pool
	s.mu.Unlock()
	if pool == nil {
		return nil, errNotRunning
	}
	q := store.New(pool)
	r, err := q.GetRun(ctx, id)
	if err != nil {
		return nil, wire.Errf("not_found", "no such run")
	}
	t, _ := q.GetThread(ctx, r.ThreadID)
	return json.Marshal(tunnel.RunInfo{Run: r, Thread: t})
}
