package cmd

import (
	"strings"
	"testing"
)

// A full nested page that is not the last says there may be more, even where its totalPages reaches past it.
func TestRowsOfPageNestedFullPageMayGoOn(t *testing.T) {
	body := []byte(`{"page":{"content":[{"id":"a"},{"id":"b"}],"number":0,"size":2,"totalPages":2,"totalElements":3,"last":false}}`)
	_, note, ok := rowsOfPage(body, false)
	if !ok || !strings.Contains(note, "there may be more") {
		t.Errorf("%v %q", ok, note)
	}
}
