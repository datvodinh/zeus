package runner

import (
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/runenv"
)

// envPath is the run's file of connector values, beside its tool socket.
func (r *run) envPath() string { return filepath.Join(os.TempDir(), "av-"+r.id+".env") }

// putFile moves the leased values out of env into the run's file, which a command sources and the agent's own
// process never holds, and returns the brief's line on it. The file goes when the lease runs out or the run ends.
// named are the connections the thread names: one a person has not allowed yet is added once they do.
func (r *run) putFile(env map[string]string, expiresMs int64, named []string) (string, error) {
	vals := maps.Clone(env)
	if err := runenv.WriteFile(r.envPath(), vals); err != nil {
		return "", err
	}
	clear(env)
	r.envFile = r.envPath()
	r.setRedact(vals)
	env["CONNECTORS_FILE"] = r.envFile
	if expiresMs > 0 {
		r.fileTimer = time.AfterFunc(time.Until(time.UnixMilli(expiresMs)), r.dropFile)
	}
	now := "none yet"
	if len(vals) > 0 {
		now = strings.Join(slices.Sorted(maps.Keys(vals)), ", ")
	}
	return "The values of the connections this thread names (" + strings.Join(named, ", ") + ") are in the file " + r.envFile +
		" ($CONNECTORS_FILE), not in your environment. Its variables now: " + now + ". A connection the person has not " +
		"allowed this thread yet is added once they allow it in the Inbox. For a command that needs one, source the file " +
		"first in the same command: set -a; . \"$CONNECTORS_FILE\"; set +a. Never print the file or a value: command " +
		"output shows each value as [redacted NAME].", nil
}

// serveKeys puts keys in the run's SSH agent, starting one if the run has none yet.
func (r *run) serveKeys(keys map[string]any) error {
	r.mu.Lock()
	a := r.agent
	r.mu.Unlock()
	if a != nil {
		return a.Put(keys)
	}
	a, err := runenv.StartAgent(r.sshSock(), keys)
	if err != nil {
		return err
	}
	r.mu.Lock()
	r.agent = a
	r.mu.Unlock()
	return nil
}

func (r *run) setRedact(vals map[string]string) {
	red := runenv.NewRedactor(vals)
	r.mu.Lock()
	r.redact = red
	r.mu.Unlock()
}

// askConnectors asks for each connection the thread names, in the background: one a person already allowed this
// thread, or its schedule names, is allowed at once; another waits for the Inbox. Each one allowed is leased again
// into the run's file.
func (r *run) askConnectors(ctx context.Context, names []string) {
	for _, name := range names {
		go func() {
			ap := &pb.Approval{Action: "secret", Detail: name, Why: "Hand the connection " + name + " to this thread until it resolves"}
			if ok, _ := r.ask(ctx, ap); !ok {
				return
			}
			if err := r.relet(ctx); err != nil {
				r.d.log.Warn("lease again", "run", r.id, "err", err)
				r.input("You were allowed the connection "+name+", but its values could not be fetched ("+err.Error()+
					"). Its variables are not in $CONNECTORS_FILE: say so in your report rather than work around it.", "system", false)
			}
		}()
	}
}

// relet leases the run's connections again and writes the file whole; an SSH key goes to the run's agent. An error
// when the broker gave no lease or the file could not be written.
func (r *run) relet(ctx context.Context) error {
	select {
	case <-r.ended:
		return nil
	default:
	}
	res, err := r.d.call(ctx, &pb.Request{Params: &pb.Request_LeaseGet{LeaseGet: &pb.LeaseGet{Run: r.id}}})
	if err != nil {
		return err
	}
	env := leased(res.GetLease().GetEnv(), r.a.Run.Harness)
	keys := takeKeys(env)
	r.fileMu.Lock()
	defer r.fileMu.Unlock()
	select {
	case <-r.ended:
		return nil
	default:
	}
	file := maps.Clone(env)
	if len(keys) > 0 {
		if err := r.serveKeys(keys); err != nil {
			r.d.log.Warn("the run's SSH agent", "run", r.id, "err", err)
		} else {
			// The agent's process kept the environment it started with: a command that sources the file reaches the
			// agent too.
			file["SSH_AUTH_SOCK"] = r.sshSock()
		}
	}
	if err := runenv.WriteFile(r.envFile, file); err != nil {
		return fmt.Errorf("write the run's file: %w", err)
	}
	r.ckMu.Lock()
	for _, v := range env {
		r.known = append(r.known, []byte(v))
	}
	r.ckMu.Unlock()
	r.setRedact(env)
	return nil
}

// dropFile deletes the run's file: a command that sources it from then on gets nothing.
func (r *run) dropFile() {
	if r.envFile != "" {
		_ = os.Remove(r.envFile)
	}
}

// redactEvent replaces every value of the run's file in an event's text before the transcript keeps it.
func (r *run) redactEvent(m proto.Message) {
	r.mu.Lock()
	red := r.redact
	r.mu.Unlock()
	if red.Empty() {
		return
	}
	redactMsg(red, m.ProtoReflect())
}

func redactMsg(red *runenv.Redactor, m protoreflect.Message) {
	m.Range(func(fd protoreflect.FieldDescriptor, v protoreflect.Value) bool {
		switch {
		case fd.IsList():
			l := v.List()
			for i := range l.Len() {
				switch fd.Kind() {
				case protoreflect.StringKind:
					l.Set(i, protoreflect.ValueOfString(red.String(l.Get(i).String())))
				case protoreflect.MessageKind, protoreflect.GroupKind:
					redactMsg(red, l.Get(i).Message())
				default:
				}
			}
		case fd.IsMap():
			mp := v.Map()
			mp.Range(func(k protoreflect.MapKey, mv protoreflect.Value) bool {
				switch fd.MapValue().Kind() {
				case protoreflect.StringKind:
					mp.Set(k, protoreflect.ValueOfString(red.String(mv.String())))
				case protoreflect.MessageKind, protoreflect.GroupKind:
					redactMsg(red, mv.Message())
				default:
				}
				return true
			})
		case fd.Kind() == protoreflect.StringKind:
			m.Set(fd, protoreflect.ValueOfString(red.String(v.String())))
		case fd.Kind() == protoreflect.MessageKind || fd.Kind() == protoreflect.GroupKind:
			redactMsg(red, v.Message())
		default:
		}
		return true
	})
}
