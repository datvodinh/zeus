package homes

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strconv"

	"google.golang.org/protobuf/encoding/protodelim"
	"google.golang.org/protobuf/proto"

	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// Head is the newest seq of a stream kept on a computer.
func (s *Service) Head(ctx context.Context, machine, stream string) (uint64, error) {
	res, err := s.Ask(ctx, machine, &pb.HostFrame{Kind: tunnel.KindStreamHead, Stream: stream})
	if err != nil {
		return 0, err
	}
	return strconv.ParseUint(string(res), 10, 64)
}

// Replay reads a window of a stream kept on a computer, folded the way that computer's log folds it.
func (s *Service) Replay(ctx context.Context, machine, stream string, after, upto uint64) ([]*pb.StreamEvent, error) {
	w, _ := json.Marshal(tunnel.Window{After: after, Upto: upto})
	res, err := s.Ask(ctx, machine, &pb.HostFrame{Kind: tunnel.KindStreamReplay, Stream: stream, Body: w})
	if err != nil {
		return nil, err
	}
	var out []*pb.StreamEvent
	r := bufio.NewReader(bytes.NewReader(res))
	for {
		ev := &pb.StreamEvent{}
		if err := protodelim.UnmarshalFrom(r, ev); errors.Is(err, io.EOF) {
			return out, nil
		} else if err != nil {
			return nil, err
		}
		out = append(out, ev)
	}
}

// Subscribe has sub get the events computers send for a stream, as they come.
func (s *Service) Subscribe(stream string, sub *eventlog.Sub) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.subs[stream] == nil {
		s.subs[stream] = map[*eventlog.Sub]struct{}{}
		go s.TellWatched(context.Background())
	}
	s.subs[stream][sub] = struct{}{}
}

// TellWatched sends every computer that holds projects the streams apps follow now, so each knows what is on
// someone's screen (a pull request shown there is kept current at the faster pace).
func (s *Service) TellWatched(ctx context.Context) {
	s.watching.Lock()
	defer s.watching.Unlock()
	s.mu.Lock()
	names := make([]string, 0, len(s.subs))
	for stream := range s.subs {
		names = append(names, stream)
	}
	s.mu.Unlock()
	body, _ := json.Marshal(names)
	s.Tell(ctx, &pb.HostFrame{Kind: tunnel.KindWatched, Body: body})
}

func (s *Service) Unsubscribe(stream string, sub *eventlog.Sub) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.subs[stream], sub)
	if len(s.subs[stream]) == 0 {
		delete(s.subs, stream)
		go s.TellWatched(context.Background())
	}
}

// emitted takes an event a computer stored in its log. The apps that follow its stream get it as it is, with that
// log's seq. An event on a stream every project shares (the Inbox, the list of projects) gets its place among the
// others on the broker's stream of that name, and its item's latest is kept (homes/kept).
func (s *Service) emitted(ctx context.Context, h *home, f *pb.HostFrame) {
	ev := &pb.StreamEvent{}
	if proto.Unmarshal(f.Body, ev) != nil {
		return
	}
	if pr := ev.GetProjectChanged().GetProject(); pr != nil {
		s.heard(ctx, h.d.ID, pr)
	}
	ev = s.layEvent(ev)
	if s.sharedStreams[f.Stream] {
		if s.share(ctx, h.d.ID, f.Stream, ev, ev.Seq, false) {
			// One before it never arrived: read what is missing, this one with it.
			go s.readShared(context.WithoutCancel(ctx), h.d.ID)
		}
		return
	}
	ev.Stream = f.Stream
	s.mu.Lock()
	defer s.mu.Unlock()
	for sub := range s.subs[f.Stream] {
		select {
		case sub.C <- ev:
		default:
			select {
			case sub.Behind <- struct{}{}:
			default:
			}
		}
	}
}

// catchUp has every app that follows a stream read what it lacks from the log: a computer that keeps streams is
// back, and what an app asked for while it was away was not answered.
func (s *Service) catchUp() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, subs := range s.subs {
		for sub := range subs {
			select {
			case sub.Behind <- struct{}{}:
			default:
			}
		}
	}
}
