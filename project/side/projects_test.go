package side

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

func TestHostHarnessesKeepTheOrderYouSet(t *testing.T) {
	t.Parallel()
	st := &pb.Settings{CoordinatorHosts: []*pb.CoordinatorHost{{Harness: "codex"}, {Harness: "claude-code", Model: "m"}, {Harness: "codex"}}}
	if got := HostHarnesses(st); !reflect.DeepEqual(got, []string{"codex", "claude-code", "codex"}) {
		t.Fatalf("got %v", got)
	}
	if got := HostHarnesses(&pb.Settings{}); got == nil || len(got) != 0 {
		t.Fatalf("no hosts: got %#v, want an empty list", got)
	}
}

func TestCheckHostRefusesAComputerThatDoesNotExist(t *testing.T) {
	t.Parallel()
	s, _ := unitSide(fakeDB{})
	err := (projectsHost{s}).CheckHost(context.Background(), "m_nowhere")
	if codeOf(err) != "bad_request" {
		t.Fatalf("got %v, want bad_request", err)
	}
}

func TestCheckHostDoesNotCallAStoreFailureAMissingComputer(t *testing.T) {
	t.Parallel()
	boom := errors.New("connection reset")
	s, _ := unitSide(fakeDB{err: boom})
	err := (projectsHost{s}).CheckHost(context.Background(), "m1")
	if !errors.Is(err, boom) || codeOf(err) != "" {
		t.Fatalf("got %v, want the store's error and no refusal about the computer", err)
	}
}

func TestMachineOnlineAsksTheConnectedComputers(t *testing.T) {
	t.Parallel()
	s, _ := unitSide(fakeDB{})
	if (projectsHost{s}).MachineOnline("m1") {
		t.Fatal("a computer that never connected is online")
	}
}

func TestFilesAskTheControlSideWhichComputerARequestIsFrom(t *testing.T) {
	t.Parallel()
	s, _ := unitSide(fakeDB{})
	machine, code, why := (filesHost{s}).CertMachine(httptest.NewRequest(http.MethodGet, "/v1/files/run_1", nil))
	if machine != "" || code != 401 || why != "no certificate" {
		t.Fatalf("got %q, %d, %q; want the control side's answer", machine, code, why)
	}
}

func TestWriteInstructionsRefusesAProjectThatDoesNotExist(t *testing.T) {
	t.Parallel()
	s, _ := unitSide(fakeDB{})
	for _, text := range []string{"Be brief.", ""} {
		if err := (projectsHost{s}).WriteInstructions(context.Background(), "nowhere", text); codeOf(err) != "not_found" {
			t.Errorf("text %q: got %v, want not_found", text, err)
		}
	}
}
