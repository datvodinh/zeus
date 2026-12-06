package grants

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"maps"
	"testing"
	"time"

	"pgregory.net/rapid"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/computers"
	"example.com/app/services/internal/db/gen/store"
	"example.com/app/services/internal/seam/remote"
)

// vaulted answers LeaseSecrets as the control side would: with the values.
type vaulted map[string]string

func (v vaulted) RecordLease(context.Context, string, string, string, store.Run, time.Time) {}

func (v vaulted) Connections(context.Context) []*pb.CredentialInfo {
	return nil
}

func (v vaulted) LeaseSecrets(_ context.Context, _ *computers.Machine, _ store.Run, _ []string, env map[string]string) {
	maps.Copy(env, v)
}
func (vaulted) Scopes(context.Context, string) []store.ListCredentialsForEnvRow { return nil }

// Bug: the secrets a thread needs never reached its run when the project was on its computer: the control side
// wrote them into a map that did not come back across the tunnel, and placement read the list of secrets from
// the project computer's own records, which hold none (found while building grants, by
// chat TestASecretGoesOnlyToTheComputerThatRuns).
// Property: whatever the secrets, the run's computer gets every one of them whole, no other computer gets any, and
// no value is in anything that crosses to the computer that holds the project.
func TestASecretCrossesOnlyToTheComputerItIsGrantedTo(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		want := vaulted(rapid.MapOfN(rapid.StringMatching(`[A-Z]{3,8}_KEY`), rapid.StringMatching(`val_[A-Za-z0-9]{12,24}`), 0, 5).Draw(t, "secrets"))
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
		env := map[string]string{}
		c.LeaseSecrets(context.Background(), runner, store.Run{ID: "r_1"}, []string{"any"}, env)
		for _, v := range want {
			for _, body := range crossed {
				if bytes.Contains(body, []byte(v)) {
					t.Fatalf("the value %q crossed to the project's computer: %s", v, body)
				}
			}
		}
		lease := func() *pb.Response {
			return &pb.Response{Result: &pb.Response_Lease{Lease: &pb.Lease{Env: maps.Clone(env)}}}
		}
		theirs := lease()
		srv.Fill("m_host", runner.ID, theirs)
		if !maps.Equal(theirs.GetLease().Env, map[string]string(want)) {
			t.Fatalf("the run's computer got %v, the secrets are %v", theirs.GetLease().Env, want)
		}
		for _, to := range [][2]string{{"m_host", "m_other"}, {"m_host", "m_host"}, {"m_other", runner.ID}} {
			other := lease()
			srv.Fill(to[0], to[1], other)
			if len(other.GetLease().Env) != 0 {
				t.Fatalf("from %s to %s: %v", to[0], to[1], other.GetLease().Env)
			}
		}
	})
}
