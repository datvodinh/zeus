package threads

import (
	"context"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

func TestUsageReportWithoutAMeterOrALoginIsIgnored(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		u    *pb.UsageReport
	}{
		{"no usage", &pb.UsageReport{Run: "r_1"}},
		{"no login", &pb.UsageReport{Run: "r_1", Usage: &pb.Usage{Provider: "openai", Status: "limited"}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			host := &fakeHost{}
			h := newTestHub(host, nil)
			h.UsageReport(context.Background(), c.u)
			if n := host.emitCount(); n != 0 {
				t.Fatalf("an ignored report emitted %d events", n)
			}
			if _, said := h.runLogin.Load("r_1"); said {
				t.Fatal("an ignored report still set what the run is on")
			}
		})
	}
}
