package real

import (
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// said are the coordinator's messages after a person's, those with all of these words.
func (l *lab) said(after string, words ...string) (all []string) {
	f := kit.Fold(l.app.Events("chat:" + l.project))
	at := slices.Index(f.Order, after)
	if at < 0 {
		return nil
	}
	for _, k := range f.Order[at:] {
		m := f.Items[k].GetChatMessage()
		if m != nil && m.Author == "coordinator" && !slices.ContainsFunc(words, func(w string) bool { return !strings.Contains(m.Text, w) }) {
			all = append(all, m.Text)
		}
	}
	return all
}

// tells asks the coordinator, does something meanwhile, and waits for a message with all of these words.
func (l *lab) tells(what, ask string, meanwhile func(), words ...string) {
	l.t.Helper()
	asked := l.app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: l.project, Text: ask}}).GetAccepted().GetId()
	if meanwhile != nil {
		meanwhile()
	}
	stack.Eventually(l.t, 5*time.Minute, what, func() bool { return len(l.said(asked, words...)) > 0 })
	l.note("%s: %q", what, l.said(asked))
}

func (l *lab) runsOn(a agent) {
	kit.SaveSettings(l.app, func(st *pb.Settings) {
		st.CoordinatorHosts = []*pb.CoordinatorHost{{Harness: a.harness, Model: a.model}}
	})
	l.note("the coordinator runs on %s, %s", a.harness, a.model)
}

// A coordinator starts one thread, tells what came of it, and knows what was said before after a restart, a power cut
// and with every agent there is.
func TestACoordinatorWithEveryAgent(t *testing.T) {
	l := open(t, time.Minute, "")
	if len(l.agents) == 0 {
		t.Fatal("there is no agent on this computer")
	}
	l.show("chat:" + l.project)
	first := l.agents[0]
	l.runsOn(first)
	l.tells("it tells what the thread printed", "This is a check of the app that runs you. Keep the word PELICAN in mind, you will be asked for it later. Please start exactly one thread, titled count, on the agent "+first.harness+" with the model "+first.model+". Its goal: run this one shell command once, in the foreground, and say in one short line what it printed: echo one-$((4000+242)); sleep 25; echo two-$((2400+24)). Tell me what it printed when it is done.",
		func() {
			l.app.Wait("chat:"+l.project, 3*time.Minute, "the thread", func(ev *pb.StreamEvent) bool { return ev.GetThreadStarted() != nil })
			time.Sleep(4 * time.Second)
			l.restart(l.home)
		}, "2424")
	ask := "Which word did I ask you to keep in mind, and what did the thread print last? Answer in one line."
	l.tells("after a power cut", ask, func() { time.Sleep(700 * time.Millisecond); l.cut(l.home) }, "PELICAN", "2424")
	for _, a := range append(slices.Clone(l.agents[1:]), first) {
		l.runsOn(a)
		l.tells("with "+a.harness, ask, nil, "PELICAN", "2424")
	}
	if starts := slices.DeleteFunc(l.app.Events("chat:"+l.project), func(ev *pb.StreamEvent) bool { return ev.GetThreadStarted() == nil }); len(starts) != 1 {
		t.Errorf("it started %d threads", len(starts))
	}
}
