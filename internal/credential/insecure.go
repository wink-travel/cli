package credential

// Insecure returns a store that keeps new logins in a plain file, as the person asked.
func (s *Store) Insecure() *Store {
	options := s.options
	options.Insecure = true
	return &Store{options}
}
