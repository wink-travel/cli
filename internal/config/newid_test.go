package config

import (
	"regexp"
	"testing"
)

func TestNewID(t *testing.T) {
	a, b := NewID(), NewID()
	if !regexp.MustCompile(`^[0-9a-f]{32}$`).MatchString(a) || a == b {
		t.Errorf("%q %q", a, b)
	}
}
