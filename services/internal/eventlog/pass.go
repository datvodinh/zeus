package eventlog

import (
	"context"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/ids"
)

// Pass gives an event the stream's next seq and publishes it without storing it: the stream's head moves on, and
// the event is kept by whoever passed it. It is for an event whose own log is elsewhere (a project on its computer)
// on a stream that others write to as well, so it has one place among theirs.
func (l *Log) Pass(ctx context.Context, stream string, ev *pb.StreamEvent) (*pb.StreamEvent, error) {
	m := l.lock(stream)
	m.Lock()
	defer m.Unlock()
	var seq int64
	err := l.pool.QueryRow(ctx, `INSERT INTO stream_heads (stream, seq) VALUES ($1, 1)
		ON CONFLICT (stream) DO UPDATE SET seq = stream_heads.seq + 1 RETURNING seq`, stream).Scan(&seq)
	if err != nil {
		return nil, err
	}
	ev.Stream, ev.Seq = stream, uint64(seq)
	if ev.Kind == "" {
		ev.Kind = KindOf(ev)
	}
	if ev.Visibility == "" {
		ev.Visibility = "chat"
	}
	if ev.Id == "" {
		ev.Id = ids.New("ev")
	}
	if ev.TsMs == 0 {
		ev.TsMs = time.Now().UnixMilli()
	}
	l.publish(ev)
	return ev, nil
}
