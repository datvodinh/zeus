package grants

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"maps"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"
	"pgregory.net/rapid"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/computers"
	"example.com/app/services/internal/db/gen/store"
	"example.com/app/services/internal/seam/remote"
)

// vaulted answers LeaseSecrets as the control side would: with the values.
// vaulted is a lease's plain values and the values of one connection bound to a host.
type vaulted struct{ plain, bound map[string]string }

func (v vaulted) RecordLease(context.Context, string, string, string, store.Run, time.Time) {}

func (v vaulted) Connections(context.Context) []*pb.CredentialInfo {
	return nil
}

func (v vaulted) LeaseSecrets(_ context.Context, _ *computers.Machine, _ store.Run, _ []string, l *pb.Lease) {
	maps.Copy(l.Env, v.plain)
	if len(v.bound) > 0 {
		l.Connectors = append(l.Connectors, &pb.LeasedConnector{Name: "api", Hosts: []string{"api.example.com"}, Values: maps.Clone(v.bound)})
	}
}
func (vaulted) Scopes(context.Context, string) []store.ListCredentialsForEnvRow { return nil }

// Bug: the secrets a thread needs never reached its run when the project was on its computer: the control side
// wrote them into a map that did not come back across the tunnel, and placement read the list of secrets from
// the project computer's own records, which hold none (found while building grants, by
// chat TestASecretGoesOnlyToTheComputerThatRuns).
// Property: whatever the secrets, plain or a connection's, the run's computer gets every one of them whole, no other computer gets any, and
// no value is in anything that crosses to the computer that holds the project.
func TestASecretCrossesOnlyToTheComputerItIsGrantedTo(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		secrets := func(label string) map[string]string {
			return rapid.MapOfN(rapid.StringMatching(`[A-Z]{3,8}_KEY`), rapid.StringMatching(`val_[A-Za-z0-9]{12,24}`), 0, 5).Draw(t, label)
		}
		want := vaulted{plain: secrets("plain"), bound: secrets("bound")}
		pub, key, _ := ed25519.GenerateKey(nil)
		online := computers.NewOnline()
		runner := computers.NewMachine("m_runner", "runner", nil)
		online.Add(runner)
		srv := &remote.Server{
			Credentials: want, Online: online, Stands: New(),
			Key: func(context.Context, string) ed25519.PublicKey { return pub },
		}
		var crossed [][]byte
		c := &remote.Client{
			Sign: func(msg []byte) []byte { return ed25519.Sign(key, msg) },
			Ask: func(ctx context.Context, body []byte) ([]byte, error) {
				res, err := srv.Answer(remote.From(ctx, "m_host"), body)
				crossed = append(crossed, res)
				return res, err
			},
		}
		got := &pb.Lease{Env: map[string]string{}}
		c.LeaseSecrets(context.Background(), runner, store.Run{ID: "r_1"}, []string{"any"}, got)
		all := maps.Clone(want.plain)
		maps.Copy(all, want.bound)
		for _, v := range all {
			for _, body := range crossed {
				if bytes.Contains(body, []byte(v)) {
					t.Fatalf("the value %q crossed to the project's computer: %s", v, body)
				}
			}
		}
		lease := func() *pb.Response {
			l := proto.Clone(got).(*pb.Lease)
			return &pb.Response{Result: &pb.Response_Lease{Lease: l}}
		}
		boundOf := func(res *pb.Response) map[string]string {
			out := map[string]string{}
			for _, c := range res.GetLease().GetConnectors() {
				maps.Copy(out, c.Values)
			}
			return out
		}
		theirs := lease()
		srv.Fill("m_host", runner.ID, theirs)
		if !maps.Equal(theirs.GetLease().Env, want.plain) || !maps.Equal(boundOf(theirs), want.bound) {
			t.Fatalf("the run's computer got %v and %v, the secrets are %v", theirs.GetLease().Env, boundOf(theirs), want)
		}
		for _, to := range [][2]string{{"m_host", "m_other"}, {"m_host", "m_host"}, {"m_other", runner.ID}} {
			other := lease()
			srv.Fill(to[0], to[1], other)
			if len(other.GetLease().Env) != 0 || len(boundOf(other)) != 0 {
				t.Fatalf("from %s to %s: %v %v", to[0], to[1], other.GetLease().Env, boundOf(other))
			}
		}
	})
}
