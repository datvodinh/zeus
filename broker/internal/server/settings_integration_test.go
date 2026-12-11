//go:build integration

package server

import (
	"slices"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

func TestSaveSettingsKeepsBlockedHostsAsThePolicyReadsThem(t *testing.T) {
	t.Parallel()
	s, _ := open(t, opts{})
	st := &pb.Settings{
		CoordinatorHosts: []*pb.CoordinatorHost{{Harness: "claude-code"}},
		Network:          &pb.NetworkSettings{Blocked: []string{" Ads.Example.com ", "*.tracker.io", "10.0.0.7:443"}, OnlyListedHosts: true},
	}
	if err := s.saveSettings(t.Context(), st); err != nil {
		t.Fatalf("saveSettings: %v", err)
	}
	got := s.settings(t.Context()).GetNetwork()
	if want := []string{"ads.example.com", "*.tracker.io", "10.0.0.7"}; !slices.Equal(got.GetBlocked(), want) || !got.GetOnlyListedHosts() {
		t.Fatalf("network = %v, want blocked %v and only listed hosts", got, want)
	}

	st.Network = &pb.NetworkSettings{Blocked: []string{"ftp://x"}}
	if err := s.saveSettings(t.Context(), st); err == nil {
		t.Fatal("a URL was saved as a blocked host")
	}
	if got := s.settings(t.Context()).GetNetwork(); len(got.GetBlocked()) != 3 {
		t.Fatalf("a refused save changed the network settings: %v", got)
	}
}
