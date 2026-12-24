package runner

import (
	"context"
	"maps"
	"time"

	"example.com/app/worker/daemon/doors"
	"example.com/app/worker/daemon/harness"
	"example.com/app/worker/daemon/harness/adapters"
)

func (r *run) start(ctx context.Context) error {
	// A run outlives the connection it was assigned on: a hook or tool call made later goes out on the next one.
	life := context.WithoutCancel(ctx)
	ctx, done := context.WithCancel(ctx)
	defer done()
	context.AfterFunc(r.told, done)
	if err := r.place.Folder(ctx); err != nil {
		return err
	}
	r.place.SyncDown(ctx, time.Now())
	if err := r.place.Lease(ctx); err != nil {
		return err
	}
	want := r.place.Doors(r.id)
	d, err := doors.Open(life, want)
	if err != nil {
		return err
	}
	r.mu.Lock()
	r.doors = d
	r.mu.Unlock()
	if err := r.place.FromBase(ctx, d); err != nil {
		return err
	}
	a, err := adapters.Get(r.a.Run.Harness)
	if err != nil {
		return err
	}
	file := ""
	if want.File {
		file = d.File()
	}
	prog, err := r.place.Program(ctx, r.a.Run.Model, r.a.ResumeSession, file)
	if err != nil {
		return err
	}
	spec := harness.Spec{
		Binary: prog.Binary, Cwd: r.place.Cwd(), Model: r.a.Run.Model, Prompt: r.place.Prompt(r.a.Prompt), Resume: r.a.ResumeSession,
		SystemPrompt: prog.Brief, HomeDir: prog.Home, Env: d.Env(), Timeout: prog.Timeout, Tools: prog.Tools, Call: r.place.CallTool,
	}
	maps.Copy(spec.Env, prog.Env)
	d.Give(&spec, r.place.Desk())
	p, err := a.Start(r.told, spec)
	if err != nil {
		return err
	}
	r.mu.Lock()
	r.proc = p
	early, stopped := r.early, r.stopped != ""
	r.early = nil
	r.mu.Unlock()
	if stopped {
		p.Kill()
	} else {
		for _, text := range early {
			_ = p.Send(context.Background(), text)
		}
		if want.File {
			go r.place.Keep(life, r.ended, d.Let, func(text string) { r.input(text, "system", false) })
		}
	}
	go r.pump(life)
	go r.send(life)
	return nil
}
