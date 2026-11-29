package main

import (
	"io"
	"log"
	"testing"
)

// net/http reports stray bytes from a server through the standard logger, which would print them
// past the redaction of --debug and errors.
func TestTheStandardLoggerIsSilenced(t *testing.T) {
	previous := log.Writer()
	defer log.SetOutput(previous)
	silenceStandardLog()
	if log.Writer() != io.Discard {
		t.Error("the standard logger still writes")
	}
}
