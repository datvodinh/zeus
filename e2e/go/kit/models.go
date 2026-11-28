package kit

import (
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// waitModels asks for a harness's model list and waits until a computer's CLI has answered.
func WaitModels(t *testing.T, app *stack.App, harness string) *pb.Models {
	t.Helper()
	var got *pb.Models
	stack.Eventually(t, 30*time.Second, harness+" models listed", func() bool {
		got = app.Do(&pb.Request_ModelsList{ModelsList: &pb.ModelsList{Harness: harness}}).GetModels()
		return !got.Refreshing && (len(got.Models) > 0 || got.Error != "")
	})
	return got
}
