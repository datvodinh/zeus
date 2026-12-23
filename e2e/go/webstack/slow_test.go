package webstack

import (
	"errors"
	"runtime"
	"strings"
	"testing"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
)

// beat is how often a computer tells its broker it is there; missing two takes it offline, and its screen with it. The
// stack's own second is too short for a hosted Mac, which stalls that long under the iPhone's simulator.
func beat() time.Duration {
	if runtime.GOOS == "darwin" {
		return 5 * time.Second
	}
	return 0
}

// slowStart is how long a new project is asked for again while its computer is still getting ready: the broker waits
// 20 seconds for it, and a hosted Mac can take longer to open the computer's database.
func slowStart() time.Duration {
	if runtime.GOOS == "darwin" {
		return 40 * time.Second
	}
	return 0
}

// askAgain sends a request; a new project refused because its computer is away is asked for again until within is
// over. The broker writes nothing for such a refusal.
func askAgain(within time.Duration, req *pb.Request, ask func(*pb.Request) (*pb.Response, error)) (*pb.Response, error) {
	end := time.Now().Add(within)
	for {
		res, err := ask(req)
		if err == nil || req.GetProjectCreate() == nil || !strings.Contains(err.Error(), "is offline: choose another computer") || !time.Now().Before(end) {
			return res, err
		}
	}
}

func TestAskAgain(t *testing.T) {
	away := errors.New("unavailable: coordinator is offline: choose another computer or wait for it")
	create := &pb.Request{Params: &pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{}}}
	list := &pb.Request{Params: &pb.Request_ProjectList{ProjectList: &pb.ProjectList{}}}
	for _, c := range []struct {
		name   string
		within time.Duration
		req    *pb.Request
		first  error
		asks   int
	}{
		{"a project whose computer is getting ready", time.Minute, create, away, 2},
		{"no time for a second try", 0, create, away, 1},
		{"another refusal of a project", time.Minute, create, errors.New("repository_exists: taken"), 1},
		{"another request", time.Minute, list, away, 1},
	} {
		asks := 0
		_, err := askAgain(c.within, c.req, func(*pb.Request) (*pb.Response, error) {
			asks++
			if asks == 1 {
				return nil, c.first
			}
			return &pb.Response{}, nil
		})
		if asks != c.asks || (err == nil) != (c.asks == 2) {
			t.Errorf("%s: %d asks, err %v", c.name, asks, err)
		}
	}
}
