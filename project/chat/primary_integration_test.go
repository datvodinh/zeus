//go:build integration

package chat_test

import (
	"context"
	"testing"

	"example.com/app/project/side/sidetest"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestASignedInCoordinatorTakesTheProjectsHereBackToItsFirstHost(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := sidetest.New(t)
	m, _ := w.Machine(t, "m1", "coordinator", "opencode")
	for _, id := range []string{"p1", "p2"} {
		w.Project(t, id, id)
		if _, err := w.Pool.Exec(ctx, `UPDATE projects SET coordinator_machine = 'm1' WHERE id = $1`, id); err != nil {
			t.Fatal(err)
		}
	}
	hosts := `{"coordinatorHosts":[{"harness":"opencode","model":"openai/gpt-5.5"},{"harness":"claude-code","model":"opus"}]}`
	if err := w.Q.PutSetting(ctx, store.PutSettingParams{Key: "workspace", Value: []byte(hosts)}); err != nil {
		t.Fatal(err)
	}
	if err := w.Q.UpsertCoordinatorState(ctx, store.UpsertCoordinatorStateParams{ProjectID: "p1", HostIndex: 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Q.EnqueueWake(ctx, store.EnqueueWakeParams{ID: "wk_1", ProjectID: "p2", Kind: "chat.message", Envelope: "{}"}); err != nil {
		t.Fatal(err)
	}

	done := &pb.Request{Params: &pb.Request_LoginReport{LoginReport: &pb.LoginReport{Run: "wk_1", Harness: "opencode", Done: true, Ok: true}}}
	if _, _, err := w.Side.FromMachine(ctx, m, done); err != nil {
		t.Fatal(err)
	}
	if cs, err := w.Q.GetCoordinatorState(ctx, "p1"); err != nil || cs.HostIndex != 0 {
		t.Fatalf("p1 still on host %d: %v", cs.HostIndex, err)
	}
	var back *pb.HostChanged
	for _, ev := range w.Events(t, "chat:p1") {
		if h := ev.GetHostChanged(); h != nil {
			back = h
		}
	}
	if back == nil || back.Reason != "signed_in" || back.Harness != "opencode" || back.Model != "openai/gpt-5.5" {
		t.Fatalf("p1's chat: %v", back)
	}
	for _, ev := range w.Events(t, "chat:p2") {
		if ev.GetHostChanged() != nil {
			t.Fatalf("p2 never left its first host, yet its chat says %v", ev)
		}
	}
}
