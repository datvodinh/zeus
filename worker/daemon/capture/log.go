package capture

import (
	"bytes"
	"log/slog"
	"sync"
)

// lineLog logs each line the fork prints as one record, so the daemon's log keeps the fork's own words.
type lineLog struct {
	mu  sync.Mutex
	log *slog.Logger
	buf []byte
}

func (l *lineLog) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.buf = append(l.buf, p...)
	for {
		i := bytes.IndexByte(l.buf, '\n')
		if i < 0 {
			break
		}
		if line := bytes.TrimRight(l.buf[:i], "\r"); len(line) > 0 {
			l.log.Info("sunshine", "line", string(line))
		}
		l.buf = l.buf[i+1:]
	}
	if len(l.buf) > 4096 {
		l.log.Info("sunshine", "line", string(l.buf))
		l.buf = l.buf[:0]
	}
	return len(p), nil
}
