package daemon

import (
	"errors"
	"net/http"
)

// ErrNotPaired is a computer that has not paired.
var ErrNotPaired = errors.New("this computer is not paired yet: pair it with the command from Machines, then run this again")

// ErrRemoved is a computer that its broker removed. It never connects again until it pairs as a new one.
var ErrRemoved = errors.New("this computer was removed from the broker: to use it again, pair it with a new command from Machines")

// refused is why the broker took no connection. Only its own word for a removed computer, over the connection whose
// certificate was checked, is ErrRemoved: any other refusal may pass.
func refused(res *http.Response, err error) error {
	if res != nil && res.StatusCode == http.StatusGone {
		return ErrRemoved
	}
	return err
}

// unpair ends the work here and then writes down that this computer was removed: a daemon that stops in between is
// told again. The records, the work folders and the key stay.
func (d *Daemon) unpair() {
	d.log.Warn("this computer was removed from the broker: its work stops")
	d.agents.End()
	d.desks.Sweep(nil)
	d.st.Removed = true
	if err := d.st.save("", ""); err != nil {
		d.log.Error("that this computer was removed cannot be written down", "err", err)
	}
}
