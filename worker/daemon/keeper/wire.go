package keeper

import (
	"encoding/json"
	"strings"
	"time"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"example.com/app/shared/common/text"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/agents/agent"
	"example.com/app/worker/daemon/doors"
	"example.com/app/worker/daemon/harness"
)

// told is a line from the daemon. One of its fields is set, and Opening beside an Order that starts a program. Fields
// are only ever added: a keeper lives longer than the daemon that made it.
type told struct {
	From    *uint64      `json:"from,omitempty"`
	Order   *agent.Order `json:"order,omitempty"`
	Opening *Opening     `json:"opening,omitempty"`
	Let     *doors.Given `json:"let,omitempty"`
	Have    uint64       `json:"have,omitempty"`
	Ping    bool         `json:"ping,omitempty"`
}

// says is a line to the daemon. One of its fields is set.
type says struct {
	Record   json.RawMessage `json:"record,omitempty"`
	Question *Question       `json:"question,omitempty"`
	Now      *Now            `json:"now,omitempty"`
	Pong     bool            `json:"pong,omitempty"`
	// Gap: it does not have the records any more that the daemon asked for.
	Gap bool `json:"gap,omitempty"`
	// Trouble is what a Let came to.
	Trouble string `json:"trouble,omitempty"`
}

// Opening is what a program is started with beside its order: the rest of its harness.Spec, and what its doors need.
// The keeper has it in memory only.
type Opening struct {
	// Self is the daemon's binary: the program's helpers are run from it.
	Self string `json:"self"`
	// Environ is what the daemon itself has in its environment, so that a program has it too. Without it that is what
	// the keeper was started with.
	Environ []string `json:"environ,omitempty"`
	Binary  string   `json:"binary,omitempty"`
	Cwd     string   `json:"cwd"`
	Home    string   `json:"home,omitempty"`
	Brief   string   `json:"brief,omitempty"`
	// Env goes over what the doors set.
	Env map[string]string `json:"env,omitempty"`
	// Tools are those of the harness's own that it may use: nil is all of them, an empty list none.
	Tools   []string      `json:"tools"`
	Timeout time.Duration `json:"timeout,omitempty"`
	// Computer offers it the computer's tools as well.
	Computer bool        `json:"computer,omitempty"`
	Jail     doors.Jail  `json:"jail,omitzero"`
	Given    doors.Given `json:"given,omitzero"`
	File     bool        `json:"file,omitempty"`
	// Only are the tools of a program that reaches nothing else.
	Only *doors.Server `json:"only,omitempty"`
	// Offers are our tools for a harness that has them from the keeper itself: it takes no server.
	Offers []harness.ToolDef `json:"offers,omitempty"`
	// Push is the socket where the daemon takes what git sends to the push gate.
	Push string `json:"push,omitempty"`
	// Refused is why there cannot be this program. It is over before it begins then.
	Refused string `json:"refused,omitempty"`
}

// Question is what a program asks before it goes on. A Reply answers it: for a step Failed is no, with the reason in
// Text; for a credential Text is the protocol's GitCredential in JSON.
type Question struct {
	ID         string
	Program    string
	Step       *pb.Approval
	Credential *pb.GitCredentialGet
}

// Now says that the daemon has heard everything there is, and what is open: the calls and questions that wait for a
// Reply, and the orders whose text the program has not read.
type Now struct {
	Waits  []string `json:"waits,omitempty"`
	Unread []string `json:"unread,omitempty"`
}

type question struct {
	ID         string          `json:"id"`
	Program    string          `json:"program"`
	Step       json.RawMessage `json:"step,omitempty"`
	Credential json.RawMessage `json:"credential,omitempty"`
}

// MarshalJSON has the protocol's own JSON in it.
func (q *Question) MarshalJSON() ([]byte, error) {
	w := question{ID: q.ID, Program: q.Program}
	if q.Step != nil {
		w.Step = pack(q.Step)
	}
	if q.Credential != nil {
		w.Credential = pack(q.Credential)
	}
	return json.Marshal(w)
}

// UnmarshalJSON is its counterpart.
func (q *Question) UnmarshalJSON(b []byte) error {
	var w question
	if err := json.Unmarshal(b, &w); err != nil {
		return err
	}
	*q = Question{ID: w.ID, Program: w.Program}
	if len(w.Step) > 0 {
		q.Step = &pb.Approval{}
		if err := unpack(w.Step, q.Step); err != nil {
			return err
		}
	}
	if len(w.Credential) > 0 {
		q.Credential = &pb.GitCredentialGet{}
		return unpack(w.Credential, q.Credential)
	}
	return nil
}

// pack is a message in JSON. A text that was cut in the middle of a letter is none in the protocol, and is mended.
func pack(m proto.Message) json.RawMessage {
	b, err := protojson.Marshal(m)
	if err != nil {
		text.InMessage(m.ProtoReflect(), func(s string) string { return strings.ToValidUTF8(s, "�") })
		b, _ = protojson.Marshal(m)
	}
	return b
}

func unpack(b []byte, m proto.Message) error {
	return protojson.UnmarshalOptions{DiscardUnknown: true}.Unmarshal(b, m)
}
