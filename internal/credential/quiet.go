package credential

// Quiet returns a store that tells nobody that there is no keychain. It is for a cache of short-lived
// tokens that nothing is lost without, which a headless machine would otherwise be warned about at every
// start.
func (s *Store) Quiet() *Store {
	options := s.options
	options.Warn = nil
	return NewStore(options)
}
