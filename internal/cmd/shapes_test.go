package cmd

import (
	"encoding/json"
	"testing"

	"github.com/wink-travel/cli/internal/cmd/generated"
)

// The catalog shows a shape it cannot read as {}, so every one in the table has to be JSON.
func TestEveryGeneratedShapeIsJSON(t *testing.T) {
	for _, o := range generated.Operations() {
		if o.BodySchema != "" && !json.Valid([]byte(o.BodySchema)) {
			t.Errorf("%s: the shape of the body is not JSON", o.ID)
		}
		for _, s := range o.Shapes {
			if !json.Valid([]byte(s.Schema)) {
				t.Errorf("%s: the shape of %s is not JSON", o.ID, s.Name)
			}
		}
	}
}
