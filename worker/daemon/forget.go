package daemon

// forget removes what this computer keeps of a deleted project outside its records: its agents, its threads' folders, the
// project's clone, and the copy it keeps as the project's standby. The records themselves go with the broker's
// own word to the computer that holds them.
func (d *Daemon) forget(project string) {
	d.agents.Forget(project)
	d.places.Forget(project)
	d.coord.ForgetClone(project)
	if err := d.host.Forget(project); err != nil {
		d.log.Warn("a deleted project's copy is not removed", "project", project, "err", err)
	}
}
