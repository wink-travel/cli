package credential

// Quiet returns a store that does not warn that there is no keychain. It is for a cache of short-lived
// tokens, which a headless machine would otherwise be warned about at every start. Any other warning is
// still given, and without a keychain the tokens are in a plain file.
func (s *Store) Quiet() *Store {
	options := s.options
	options.NoKeychainNotice = true
	return NewStore(options)
}
