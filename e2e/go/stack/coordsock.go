package stack

// DialCoordinator pairs a computer in the coordinator role and connects as it without a daemon: a test plays the
// computer itself, to time or check what the broker does with a wake's live output with no host process in between.
// Its Wakes are the turns the broker hands it.
func (b *Broker) DialCoordinator() *RawDaemon {
	b.t.Helper()
	app := b.ownerApp()
	defer app.Close()
	m := b.Pair(app, MachineOpts{Name: CoordinatorName, Role: "coordinator"})
	m.Proc.Stop()
	return m.Raw(b)
}
