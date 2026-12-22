package fleet

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/encoding/protojson"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

const maxName = 64

// checkedName is a computer's name trimmed, or an error when it is empty, too long or more than one line.
func checkedName(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", wire.Errf("bad_request", "a computer needs a name")
	}
	if utf8.RuneCountInString(s) > maxName {
		return "", wire.Errf("bad_request", "a name is at most %d characters", maxName)
	}
	if strings.ContainsAny(s, "\n\r\t") {
		return "", wire.Errf("bad_request", "a name is one line")
	}
	return s, nil
}

// Rename gives a computer a new name. An agent's "Runs on" list and a connection's computers name computers by
// name, so they follow it; while another computer still has the old name they keep it as well. A connected
// daemon's session takes the name too, so its next runs carry it.
func (s *Machines) Rename(ctx context.Context, who, id, name string) error {
	name, err := checkedName(name)
	if err != nil {
		return err
	}
	m, err := s.q.GetMachine(ctx, id)
	if err != nil || m.Status == "revoked" {
		return wire.Errf("not_found", "no such machine")
	}
	old := m.Name
	if old == name {
		return nil
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if m, err = q.SetMachineName(ctx, store.SetMachineNameParams{ID: id, Name: name}); err != nil {
			return err
		}
		others, err := q.CountMachinesNamed(ctx, old)
		if err != nil {
			return err
		}
		keep := others > 0
		if err := q.RenameInCredentialScopes(ctx, store.RenameInCredentialScopesParams{OldName: old, NewName: name, KeepOld: keep}); err != nil {
			return err
		}
		return renameInAgents(ctx, q, old, name, keep)
	})
	if err != nil {
		return err
	}
	if d := s.online.Get(id); d != nil {
		d.Rename(name)
	}
	s.host.Audit(ctx, who, "machine.rename", map[string]string{"machine": id, "from": old, "to": name})
	s.host.Emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "machine:" + id, Kind: "computer.updated", Body: &pb.StreamEvent_Computer{Computer: &pb.ComputerChanged{Machine: s.View(ctx, m)}}})
	return nil
}

// renameInAgents has each agent's "Runs on" list name the computer by its new name.
func renameInAgents(ctx context.Context, q *store.Queries, old, name string, keepOld bool) error {
	var raw []json.RawMessage
	b, err := q.GetSetting(ctx, "agents")
	if err != nil || json.Unmarshal(b, &raw) != nil {
		return nil //nolint:nilerr // no agents, or none that read (agents.List reads none either): nothing names it
	}
	changed := false
	for i, r := range raw {
		a := &pb.Agent{}
		if (protojson.UnmarshalOptions{DiscardUnknown: true}).Unmarshal(r, a) != nil || !slices.Contains(a.Machines, old) {
			continue
		}
		a.Machines = renamedIn(a.Machines, old, name, keepOld)
		if raw[i], err = protojson.Marshal(a); err != nil {
			return err
		}
		changed = true
	}
	if !changed {
		return nil
	}
	out, _ := json.Marshal(raw)
	return q.PutSetting(ctx, store.PutSettingParams{Key: "agents", Value: out})
}

// renamedIn is a list of computer names with old renamed to name, the way RenameInCredentialScopes does it.
func renamedIn(names []string, old, name string, keepOld bool) []string {
	switch {
	case slices.Contains(names, name) && keepOld:
		return names
	case slices.Contains(names, name):
		return slices.DeleteFunc(slices.Clone(names), func(n string) bool { return n == old })
	case keepOld:
		return append(slices.Clone(names), name)
	}
	out := slices.Clone(names)
	for i, n := range out {
		if n == old {
			out[i] = name
		}
	}
	return out
}
