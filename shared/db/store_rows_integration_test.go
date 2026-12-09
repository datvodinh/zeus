//go:build integration

package db_test

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"example.com/app/shared/db/dbtest"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
)

func TestASetupCodeIsRedeemedOnceAndNotAfterItRanOut(t *testing.T) {
	t.Parallel()
	q := store.New(dbtest.Pool(t))
	good, old := []byte("hash-good"), []byte("hash-old")
	if err := q.CreateSetupCode(ctx, store.CreateSetupCodeParams{CodeHash: good, Name: "mac", Role: "agent", Env: "dev", ExpiresAt: pgval.Tsz(time.Now().Add(time.Hour)), Description: "desk"}); err != nil {
		t.Fatal(err)
	}
	if err := q.CreateSetupCode(ctx, store.CreateSetupCodeParams{CodeHash: old, Name: "old", Role: "agent", Env: "dev", ExpiresAt: pgval.Tsz(time.Now().Add(-time.Second))}); err != nil {
		t.Fatal(err)
	}
	code, err := q.RedeemSetupCode(ctx, good)
	if err != nil || code.Name != "mac" || code.Role != "agent" || code.Description != "desk" || !code.UsedAt.Valid {
		t.Fatalf("redeem = %+v, %v", code, err)
	}
	if _, err := q.RedeemSetupCode(ctx, good); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("a code was redeemed twice: %v", err)
	}
	if _, err := q.RedeemSetupCode(ctx, old); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("a code that ran out was redeemed: %v", err)
	}
	if _, err := q.RedeemSetupCode(ctx, []byte("never made")); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("a code that was never made was redeemed: %v", err)
	}
	if err := q.CreateSetupCode(ctx, store.CreateSetupCodeParams{CodeHash: good, Name: "again", ExpiresAt: pgval.Tsz(time.Now().Add(time.Hour))}); !uniqueViolation(err) {
		t.Fatalf("the same code made twice: %v", err)
	}
}

func machine(t *testing.T, q *store.Queries, id string, facts string) store.Machine {
	t.Helper()
	m, err := q.CreateMachine(ctx, store.CreateMachineParams{ID: id, Name: id, Role: "agent", Env: "dev", Os: "darwin", Arch: "arm64", Facts: []byte(facts), PublicKey: []byte("key-" + id)})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestAMachineStartsPendingAndARevokedOneIsNotListed(t *testing.T) {
	t.Parallel()
	q := store.New(dbtest.Pool(t))
	m := machine(t, q, "m1", `{}`)
	if m.Status != "pending" {
		t.Fatalf("a new machine is %s", m.Status)
	}
	machine(t, q, "m2", `{}`)
	if _, err := q.CreateMachine(ctx, store.CreateMachineParams{ID: "m3", Name: "copy", Facts: []byte(`{}`), PublicKey: []byte("key-m1")}); !uniqueViolation(err) {
		t.Fatalf("two machines with one key: %v", err)
	}
	if m, err := q.SetMachineStatus(ctx, store.SetMachineStatusParams{ID: "m1", Status: "approved"}); err != nil || m.Status != "approved" {
		t.Fatalf("approve: %v, %v", m.Status, err)
	}
	if _, err := q.SetMachineStatus(ctx, store.SetMachineStatusParams{ID: "m2", Status: "revoked"}); err != nil {
		t.Fatal(err)
	}
	list, err := q.ListMachines(ctx)
	if err != nil || len(list) != 1 || list[0].ID != "m1" {
		t.Fatalf("ListMachines = %v, %v", list, err)
	}
	if got, err := q.GetMachineByKey(ctx, []byte("key-m2")); err != nil || got.ID != "m2" || got.Status != "revoked" {
		t.Fatalf("a revoked machine by key: %+v, %v", got, err)
	}
	if _, err := q.GetMachine(ctx, "m_none"); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("a machine that is not there: %v", err)
	}
	if _, err := q.SetMachineStatus(ctx, store.SetMachineStatusParams{ID: "m_none", Status: "approved"}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("approving a machine that is not there: %v", err)
	}
}

func TestMergingFactsSetsOnlyTheKeysGiven(t *testing.T) {
	t.Parallel()
	q := store.New(dbtest.Pool(t))
	machine(t, q, "m1", `{"capacity":2,"hostOn":false,"harnesses":["codex"]}`)
	if _, err := q.MergeMachineFacts(ctx, store.MergeMachineFactsParams{ID: "m1", Patch: []byte(`{"hostOn":true}`)}); err != nil {
		t.Fatal(err)
	}
	raw, err := q.MergeMachineFacts(ctx, store.MergeMachineFactsParams{ID: "m1", Patch: []byte(`{"description":"desk"}`)})
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Capacity    int
		HostOn      bool
		Harnesses   []string
		Description string
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	if f.Capacity != 2 || !f.HostOn || len(f.Harnesses) != 1 || f.Description != "desk" {
		t.Fatalf("facts = %s", raw)
	}
	if _, err := q.MergeMachineFacts(ctx, store.MergeMachineFactsParams{ID: "m1", Patch: []byte(`not json`)}); err == nil {
		t.Fatal("a patch that is not JSON was merged")
	}
	if _, err := q.MergeMachineFacts(ctx, store.MergeMachineFactsParams{ID: "m_none", Patch: []byte(`{}`)}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("merging into a machine that is not there: %v", err)
	}
}

func TestAProjectHasOneHomeAndPuttingItAgainMovesIt(t *testing.T) {
	t.Parallel()
	q := seed(t)
	machine(t, q, "m1", `{}`)
	machine(t, q, "m2", `{}`)
	if _, err := q.GetProjectHome(ctx, "p1"); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("a project with no home: %v", err)
	}
	for _, m := range []string{"m1", "m2"} {
		if err := q.PutProjectHome(ctx, store.PutProjectHomeParams{ProjectID: "p1", MachineID: m}); err != nil {
			t.Fatal(err)
		}
		if got, err := q.GetProjectHome(ctx, "p1"); err != nil || got != m {
			t.Fatalf("home = %q, %v; want %s", got, err, m)
		}
	}
	homes, err := q.ListProjectHomes(ctx)
	if err != nil || len(homes) != 1 {
		t.Fatalf("ListProjectHomes = %v, %v", homes, err)
	}
}

func TestAStateChangeIsReplacedByPathAndDoneOnlyAtTheVersionThatWasRead(t *testing.T) {
	t.Parallel()
	q := seed(t)
	put := func(path, body string) {
		t.Helper()
		if err := q.PutStateChange(ctx, store.PutStateChangeParams{ProjectID: "p1", Path: path, Body: []byte(body), Message: "m " + body}); err != nil {
			t.Fatal(err)
		}
	}
	put("memory/a.md", "one")
	put("memory/b.md", "other")
	read, err := q.PendingStateChange(ctx, store.PendingStateChangeParams{ProjectID: "p1", Path: "memory/a.md"})
	if err != nil || read.Version != 1 || string(read.Body) != "one" {
		t.Fatalf("pending = %+v, %v", read, err)
	}
	put("memory/a.md", "two")
	if n, _ := q.CountStateChanges(ctx, "p1"); n != 2 {
		t.Fatalf("%d pending changes, want one per path", n)
	}
	// Written again since it was read: finishing the old version must leave the new one pending.
	if err := q.DoneStateChange(ctx, store.DoneStateChangeParams{ID: read.ID, Version: read.Version}); err != nil {
		t.Fatal(err)
	}
	now, err := q.PendingStateChange(ctx, store.PendingStateChangeParams{ProjectID: "p1", Path: "memory/a.md"})
	if err != nil || now.Version != 2 || string(now.Body) != "two" || now.Message != "m two" {
		t.Fatalf("after a stale done: %+v, %v", now, err)
	}
	if err := q.DoneStateChange(ctx, store.DoneStateChangeParams{ID: now.ID, Version: now.Version}); err != nil {
		t.Fatal(err)
	}
	left, err := q.PendingStateChanges(ctx, "p1")
	if err != nil || len(left) != 1 || left[0].Path != "memory/b.md" {
		t.Fatalf("left = %v, %v", left, err)
	}
	if err := q.PutStateChange(ctx, store.PutStateChangeParams{ProjectID: "p_none", Path: "x", Body: []byte{}}); !foreignKeyViolation(err) {
		t.Fatalf("a change of no project: %v", err)
	}
}

func TestAProjectIdIsUsedOnceAndItsThreadsGoWithIt(t *testing.T) {
	t.Parallel()
	pool := dbtest.Pool(t)
	q := store.New(pool)
	if _, err := q.CreateProject(ctx, store.CreateProjectParams{ID: "p1", Name: "One", Instructions: "be kind"}); err != nil {
		t.Fatal(err)
	}
	if _, err := q.CreateProject(ctx, store.CreateProjectParams{ID: "p1", Name: "Again"}); !uniqueViolation(err) {
		t.Fatalf("a project id used twice: %v", err)
	}
	thread(t, q, "th_1", "working")
	if _, err := run(q, "r_1", "th_1", "running"); err != nil {
		t.Fatal(err)
	}
	if _, err := q.CreateThread(ctx, store.CreateThreadParams{ID: "th_x", ProjectID: "p_none", Needs: []byte(`{}`)}); !foreignKeyViolation(err) {
		t.Fatalf("a thread of no project: %v", err)
	}
	p, err := q.GetProject(ctx, "p1")
	if err != nil || p.Name != "One" || p.Instructions != "be kind" {
		t.Fatalf("GetProject = %+v, %v", p, err)
	}
	if _, err := pool.Exec(ctx, "DELETE FROM projects WHERE id = 'p1'"); err != nil {
		t.Fatal(err)
	}
	if _, err := q.GetThread(ctx, "th_1"); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("the thread of a deleted project: %v", err)
	}
	if _, err := q.GetRun(ctx, "r_1"); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("the run of a deleted project: %v", err)
	}
}

func TestEventQueriesKeepEachStreamsOrder(t *testing.T) {
	t.Parallel()
	q := store.New(dbtest.Pool(t))
	if head, err := q.StreamHead(ctx, "s"); err != nil || head != 0 {
		t.Fatalf("the head of a stream with nothing = %d, %v", head, err)
	}
	for i := int64(1); i <= 5; i++ {
		seq, err := q.NextSeq(ctx, "s")
		if err != nil || seq != i {
			t.Fatalf("NextSeq = %d, %v; want %d", seq, err, i)
		}
		kind := "step"
		if i == 3 {
			kind = "plan"
		}
		if err := q.InsertEvent(ctx, store.InsertEventParams{Stream: "s", Seq: seq, ID: "e", Kind: kind, Ts: pgval.Tsz(time.Now()), Body: []byte(`{}`)}); err != nil {
			t.Fatal(err)
		}
	}
	if seq, err := q.NextSeq(ctx, "other"); err != nil || seq != 1 {
		t.Fatalf("another stream starts at %d, %v", seq, err)
	}
	if err := q.InsertEvent(ctx, store.InsertEventParams{Stream: "s", Seq: 3, ID: "dup", Kind: "step", Ts: pgval.Tsz(time.Now()), Body: []byte(`{}`)}); !uniqueViolation(err) {
		t.Fatalf("two events at one seq: %v", err)
	}
	since, err := q.EventsSince(ctx, store.EventsSinceParams{Stream: "s", Seq: 2, Limit: 2})
	if err != nil || len(since) != 2 || since[0].Seq != 3 || since[1].Seq != 4 {
		t.Fatalf("EventsSince = %v, %v", since, err)
	}
	last, err := q.LastEvents(ctx, store.LastEventsParams{Stream: "s", Column2: []string{"step"}, Limit: 3})
	if err != nil || len(last) != 3 || last[0].Seq != 2 || last[1].Seq != 4 || last[2].Seq != 5 {
		t.Fatalf("LastEvents = %v, %v", last, err)
	}
	steps, err := q.StepEvents(ctx, store.StepEventsParams{Stream: "s", After: 1, Lim: 2})
	if err != nil || len(steps) != 2 || steps[0].Seq != 2 || steps[1].Seq != 4 {
		t.Fatalf("StepEvents = %v, %v", steps, err)
	}
	if head, _ := q.StreamHead(ctx, "s"); head != 5 {
		t.Fatalf("head = %d", head)
	}
}
