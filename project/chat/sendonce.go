package chat

import (
	"context"
	"sync"
	"time"

	"example.com/app/shared/common/who"
	pb "example.com/app/shared/gen/protocolv1"
)

// sendKept is how long a chat remembers an app's id for a message it took.
const sendKept = 10 * time.Minute

// Send posts a chat.send once per app id: a repeat waits for the first and answers its message's id.
func (s *Coordinator) Send(ctx context.Context, who who.Identity, cs *pb.ChatSend) (string, error) {
	post := func() (string, error) {
		return s.UserChat(ctx, who, cs.Project, cs.Text, cs.ReplyTo, cs.Attachments...)
	}
	if cs.ClientId == "" {
		return post()
	}
	return s.sent.do(ctx, who.UserID+"\x00"+cs.Project+"\x00"+cs.ClientId, post)
}

type sentOnce struct {
	mu sync.Mutex
	m  map[string]*sentMessage
}

type sentMessage struct {
	done chan struct{}
	id   string
	err  error
	at   time.Time
}

func (o *sentOnce) do(ctx context.Context, key string, post func() (string, error)) (string, error) {
	for {
		o.mu.Lock()
		if o.m == nil {
			o.m = map[string]*sentMessage{}
		}
		now := time.Now()
		for k, e := range o.m {
			if !e.at.IsZero() && now.Sub(e.at) > sendKept {
				delete(o.m, k)
			}
		}
		e, ok := o.m[key]
		if !ok {
			e = &sentMessage{done: make(chan struct{})}
			o.m[key] = e
			o.mu.Unlock()
			e.id, e.err = post()
			o.mu.Lock()
			e.at = time.Now()
			if e.err != nil {
				delete(o.m, key)
			}
			o.mu.Unlock()
			close(e.done)
			return e.id, e.err
		}
		o.mu.Unlock()
		select {
		case <-e.done:
		case <-ctx.Done():
			return "", ctx.Err()
		}
		if e.err == nil {
			return e.id, nil
		}
	}
}
