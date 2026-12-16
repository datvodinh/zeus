package side

import (
	"net/http"
	"reflect"
	"slices"
	"testing"
)

func patterns(routes map[string]http.HandlerFunc) []string {
	var out []string
	for p := range routes {
		out = append(out, p)
	}
	slices.Sort(out)
	return out
}

func TestAppRoutesAreTheThreadFileAndArtifactPaths(t *testing.T) {
	t.Parallel()
	s, _ := unitSide(fakeDB{})
	want := []string{
		"GET /v1/artifacts/{project}/{name}/raw", "GET /v1/files/{project}/raw", "GET /v1/files/{project}/thumb", "GET /v1/threads/{id}/cover",
		"GET /v1/threads/{id}/steps/{index}", "POST /v1/files/{project}/upload",
	}
	if got := patterns(s.AppRoutes()); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestMachineRoutesAreAboutARun(t *testing.T) {
	t.Parallel()
	s, _ := unitSide(fakeDB{})
	want := []string{
		"DELETE /v1/files/{run}/raw", "GET /v1/artifacts/{run}", "GET /v1/artifacts/{run}/comments",
		"GET /v1/artifacts/{run}/files", "GET /v1/checkpoints/{run}", "GET /v1/files/{run}", "GET /v1/files/{run}/raw",
		"POST /v1/artifacts/{run}/comments", "POST /v1/files/{run}/staged",
		"PUT /v1/artifacts/{run}", "PUT /v1/checkpoints/{run}", "PUT /v1/files/{run}/raw",
	}
	if got := patterns(s.MachineRoutes()); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestEachRouteTableRegistersOnAMux(t *testing.T) {
	t.Parallel()
	s, _ := unitSide(fakeDB{})
	for name, routes := range map[string]map[string]http.HandlerFunc{"app": s.AppRoutes(), "machine": s.MachineRoutes()} {
		mux := http.NewServeMux()
		for p, h := range routes {
			if h == nil {
				t.Errorf("%s route %q has no handler", name, p)
				continue
			}
			mux.HandleFunc(p, h)
		}
	}
}
