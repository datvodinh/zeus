package runner

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	"example.com/app/worker/daemon/runenv"
)

// envPath is the run's file of connector values, beside its tool socket.
func (r *run) envPath() string { return filepath.Join(os.TempDir(), "av-"+r.id+".env") }

// putFile moves the leased values out of env into the run's file, which a command sources and the agent's own
// process never holds, and returns the brief's line on it. The file goes when the lease runs out or the run ends.
func (r *run) putFile(env map[string]string, expiresMs int64) (string, error) {
	vals := maps.Clone(env)
	if err := runenv.WriteFile(r.envPath(), vals); err != nil {
		return "", err
	}
	clear(env)
	r.envFile = r.envPath()
	r.redact = runenv.NewRedactor(vals)
	env["CONNECTORS_FILE"] = r.envFile
	if expiresMs > 0 {
		r.fileTimer = time.AfterFunc(time.Until(time.UnixMilli(expiresMs)), r.dropFile)
	}
	names := slices.Sorted(maps.Keys(vals))
	return "Connection values (" + strings.Join(names, ", ") + ") are in the file " + r.envFile + " ($CONNECTORS_FILE), not in your " +
		"environment. For a command that needs them, source it first in the same command: set -a; . \"$CONNECTORS_FILE\"; set +a. " +
		"Never print the file or a value: command output shows each value as [redacted NAME].", nil
}

// dropFile deletes the run's file: a command that sources it from then on gets nothing.
func (r *run) dropFile() {
	if r.envFile != "" {
		_ = os.Remove(r.envFile)
	}
}

// redactEvent replaces every value of the run's file in an event's text before the transcript keeps it.
func (r *run) redactEvent(m proto.Message) {
	if r.redact.Empty() {
		return
	}
	redactMsg(r.redact, m.ProtoReflect())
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
