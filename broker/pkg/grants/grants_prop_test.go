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

	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam"
	"example.com/app/shared/seam/remote"
)

// vaulted answers LeaseSecrets as the control side would: with the values, and the hosts of one connection.
type vaulted struct{ values map[string]string }

func (v vaulted) RecordLease(context.Context, string, string, store.Run, time.Time) {}

func (v vaulted) Connections(context.Context) []*pb.CredentialInfo {
	return nil
}

func (v vaulted) LeaseSecrets(_ context.Context, _ *computers.Machine, _ store.Run, _ string, _ []string, l *pb.Lease) error {
	maps.Copy(l.Env, v.values)
	l.Connectors = append(l.Connectors, &pb.LeasedConnector{Name: "api", Hosts: []string{"api.example.com"}})
	return nil
}
func (vaulted) Scopes(context.Context) []store.ListRunCredentialsRow { return nil }

func (vaulted) Allow(context.Context, seam.ConnectionAt, string) {}

func (vaulted) Release(context.Context, seam.ConnectionAt) {}

// Bug: a project's computer lost a thread's secrets on the way back across the tunnel (chat
// TestASecretGoesOnlyToTheComputerThatRuns). Property: the run's computer gets every secret whole, no other computer
// gets any, and no value crosses to the computer that holds the project.
func TestASecretCrossesOnlyToTheComputerItIsGrantedTo(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		secrets := func(label string) map[string]string {
			return rapid.MapOfN(rapid.StringMatching(`[A-Z]{3,8}_KEY`), rapid.StringMatching(`val_[A-Za-z0-9]{12,24}`), 0, 5).Draw(t, label)
		}
		want := vaulted{values: secrets("values")}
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
		if err := c.LeaseSecrets(context.Background(), runner, store.Run{ID: "r_1"}, "", []string{"any"}, got); err != nil {
			t.Fatal(err)
		}
		for _, v := range want.values {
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
		theirs := lease()
		srv.Fill("m_host", runner.ID, theirs)
		if !maps.Equal(theirs.GetLease().Env, want.values) || len(theirs.GetLease().Connectors) != 1 {
			t.Fatalf("the run's computer got %v, the secrets are %v", theirs.GetLease(), want)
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
