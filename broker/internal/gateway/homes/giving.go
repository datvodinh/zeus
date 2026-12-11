package homes

// Give lets one snapshot at a time be read from a computer: its daemon keeps one, and the begin of a second drops
// the first, so a standby copy and a backup read together took each other's pieces. done lets it go; ok is false
// while another is being read.
func (s *Service) Give(machine string) (done func(), ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.giving[machine] {
		return nil, false
	}
	s.giving[machine] = true
	return func() {
		s.mu.Lock()
		delete(s.giving, machine)
		s.mu.Unlock()
	}, true
}
