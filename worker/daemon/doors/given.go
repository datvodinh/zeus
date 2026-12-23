package doors

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	"example.com/app/worker/daemon/runenv"
)

// Given is what an agent's connections give it: values by the variable each is under, private keys among them, until a
// time (none, when it is zero).
type Given struct {
	Values map[string]string `json:"values,omitempty"`
	Until  time.Time         `json:"until,omitzero"`
}

// Names are the variables of its values, and those of its private keys: a program has a key through an SSH agent of its
// own, and never as a value.
func (g Given) Names() (values, keys []string) {
	v, k := g.split()
	return slices.Sorted(maps.Keys(v)), slices.Sorted(maps.Keys(k))
}

func (g Given) split() (values map[string]string, keys map[string]any) {
	values, keys = map[string]string{}, map[string]any{}
	for name, v := range g.Values {
		if key, ok := runenv.PrivateKey(v); ok {
			keys[name] = key
		} else {
			values[name] = v
		}
	}
	return values, keys
}

// File is where a program finds the values of its connections.
func (d *Doors) File() string { return d.path("av", ".env") }

func (d *Doors) give() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	values, keys := d.c.Given.split()
	if len(keys) > 0 {
		if err := d.serve(keys); err != nil {
			return err
		}
		d.env["SSH_AUTH_SOCK"] = d.path("ak", ".sock")
	}
	if !d.c.File {
		maps.Copy(d.env, values)
		return nil
	}
	d.env["CONNECTORS_FILE"] = d.File()
	d.hide = runenv.NewRedactor(values)
	return d.write(values, d.c.Given.Until)
}

// Let is what its connections give from now on. A command that reads the file has it at once. What they gave before
// stays hidden.
func (d *Doors) Let(g Given) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed || !d.c.File {
		return nil
	}
	values, keys := g.split()
	d.hide = d.hide.And(values)
	var err error
	if len(keys) > 0 {
		if err = d.serve(keys); err == nil {
			// The program keeps the environment that it started with, so the file names the agent too.
			values["SSH_AUTH_SOCK"] = d.path("ak", ".sock")
		}
	}
	if werr := d.write(values, g.Until); werr != nil {
		return fmt.Errorf("write the file of values: %w", werr)
	}
	return err
}

func (d *Doors) serve(keys map[string]any) (err error) {
	if d.keys != nil {
		return d.keys.Put(keys)
	}
	d.keys, err = runenv.StartAgent(d.path("ak", ".sock"), keys)
	return err
}

func (d *Doors) write(values map[string]string, until time.Time) error {
	if err := runenv.WriteFile(d.File(), values); err != nil {
		return err
	}
	var t *time.Timer
	if !until.IsZero() {
		t = time.AfterFunc(time.Until(until), func() {
			d.mu.Lock()
			defer d.mu.Unlock()
			if d.lapse == t {
				_ = os.Remove(d.File())
			}
		})
	}
	d.lapse = t
	return nil
}

// Hide replaces every value of its connections in m by the name of its variable.
func (d *Doors) Hide(m proto.Message) {
	if red := d.redactor(); !red.Empty() {
		Texts(m.ProtoReflect(), red.String)
	}
}

// Hidden is s after Hide: for a text of which only a part is kept.
func (d *Doors) Hidden(s string) string { return d.redactor().String(s) }

func (d *Doors) redactor() *runenv.Redactor {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.hide
}

// Texts replaces every text in m, however deep it is, by what do makes of it.
func Texts(m protoreflect.Message, do func(string) string) {
	m.Range(func(fd protoreflect.FieldDescriptor, v protoreflect.Value) bool {
		switch {
		case fd.IsList():
			l := v.List()
			for i := range l.Len() {
				switch fd.Kind() {
				case protoreflect.StringKind:
					l.Set(i, protoreflect.ValueOfString(do(l.Get(i).String())))
				case protoreflect.MessageKind, protoreflect.GroupKind:
					Texts(l.Get(i).Message(), do)
				default:
				}
			}
		case fd.IsMap():
			mp := v.Map()
			mp.Range(func(k protoreflect.MapKey, mv protoreflect.Value) bool {
				switch fd.MapValue().Kind() {
				case protoreflect.StringKind:
					mp.Set(k, protoreflect.ValueOfString(do(mv.String())))
				case protoreflect.MessageKind, protoreflect.GroupKind:
					Texts(mv.Message(), do)
				default:
				}
				return true
			})
		case fd.Kind() == protoreflect.StringKind:
			m.Set(fd, protoreflect.ValueOfString(do(v.String())))
		case fd.Kind() == protoreflect.MessageKind || fd.Kind() == protoreflect.GroupKind:
			Texts(v.Message(), do)
		default:
		}
		return true
	})
}
