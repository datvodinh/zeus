//go:build integration

package threads_test

import (
	"fmt"
	"slices"
	"testing"

	"example.com/app/project/side"
)

// aPersons are the steps of a story that a person takes.
var aPersons = []string{"write", "steer", "stop", "pause", "resume", "retry", "resolve", "model", "agent"}

// Bug: a thread that you wrote to, paused, resolved or gave to another agent in the moment its computer was given up
// stayed "working" with nobody at work, or went on although you had resolved it.
// Property: what is so after one step after the other is so as well when a person and a computer do something at once.
func TestAPersonAndAComputerAtOnce(t *testing.T) {
	computer := []string{"post", "post", "beat", "back", "given up"}
	stories(t, func(s *story, steps map[string]func() func()) map[string]func() {
		more := map[string]func(){}
		for k := range 2 * len(aPersons) {
			more[fmt.Sprintf("at once %d", k)] = func() {
				two := []string{aPersons[k%len(aPersons)], computer[s.one("computer's", len(computer))]}
				if s.one("order", 2) == 0 {
					slices.Reverse(two)
				}
				first, second := steps[two[0]](), steps[two[1]]()
				s.w.hook.before(1+s.one("query", 30), second, first)
			}
		}
		return more
	})
}

// Bug: when the project's side was stopped in the middle of a move, or of a message, the thread stayed "working" with
// nobody at work, or the message waited for the next one.
// Property: whenever in a step the project's side is stopped, once there is another one everything goes on.
func TestTheProjectsSideIsStoppedInTheMiddle(t *testing.T) {
	stories(t, func(s *story, steps map[string]func() func()) map[string]func() {
		more := map[string]func(){}
		for name, step := range steps {
			if slices.Contains([]string{"hear", "work", "away", "new disk", "a minute", "cannot begin", "idle", "restart"}, name) {
				continue // the project's side has no part in it
			}
			more[name+", stopped"] = func() {
				do := step()
				s.w.stopped(side.Config{Core: 1}, 1+s.one("query", 30), do)
				s.again()
				if k := s.one("a person is first", 2*len(aPersons)); k < len(aPersons) {
					steps[aPersons[k]]()()
				}
				s.w.side.Hub.ShowThreads(s.w.ctx)
				s.w.side.Hub.PlaceStrays(s.w.ctx)
				for _, c := range s.cs {
					s.beat(c)
				}
			}
		}
		return more
	})
}
