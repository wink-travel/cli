package generate

import (
	"bytes"
	_ "embed" // for the committed lists
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/wink-travel/cli/internal/operation"
)

//go:embed destructive.yaml
var committedMarks []byte

// Mark names an operation of a list. Method and path are recorded, like those of an override, so that
// an operationId that moves to another operation does not take its decision along.
type Mark struct {
	Group       string `yaml:"group"`
	OperationID string `yaml:"operationId"`
	Method      string `yaml:"method"`
	Path        string `yaml:"path"`
}

// Marks are the two lists of destructive.yaml. Every DELETE is destructive and is in neither.
type Marks struct {
	// Destructive are operations other than DELETE that ask first.
	Destructive []Mark `yaml:"destructive"`
	// Reviewed are operations that were looked at and are not destructive, though their verb sounds so.
	Reviewed []Mark `yaml:"reviewed"`
}

// suspiciousWords in the verb of an operation that is no DELETE make a decision necessary.
var suspiciousWords = []string{"cancel", "refund", "revoke", "rotate", "withdraw", "withdrawal", "purge", "reset",
	"disable", "reject", "remove", "delete", "replace", "redeliver", "expire", "void", "terminate"}

func parseMarks(body []byte) (Marks, error) {
	var marks Marks
	decoder := yaml.NewDecoder(bytes.NewReader(body))
	decoder.KnownFields(true)
	if err := decoder.Decode(&marks); err != nil && !errors.Is(err, io.EOF) {
		return Marks{}, fmt.Errorf("destructive.yaml: %w", err)
	}
	for _, m := range slices.Concat(marks.Destructive, marks.Reviewed) {
		if m.Group == "" || m.OperationID == "" || m.Method == "" || m.Path == "" {
			return Marks{}, fmt.Errorf("destructive.yaml: %q needs group, operationId, method and path", m.OperationID)
		}
	}
	return marks, nil
}

// applyMarks returns the operations with Destructive set, and the reasons it cannot: an entry whose
// operation is gone or moved or is a DELETE, an operation in both lists, and an operation that is no
// DELETE and no read, has a destructive-sounding verb and is in neither list.
func applyMarks(found []operation.Operation, marks Marks) ([]operation.Operation, []error) {
	byKey := map[string]operation.Operation{}
	for _, o := range found {
		byKey[o.Group+" "+o.ID] = o
	}
	var failures []error
	check := func(list string, entries []Mark) map[string]bool {
		listed := map[string]bool{}
		for _, m := range entries {
			key := m.Group + " " + m.OperationID
			switch o, there := byKey[key]; {
			case !there:
				failures = append(failures, fmt.Errorf("%s of destructive.yaml names %s, which is gone", list, key))
			case o.Method != m.Method || o.Path != m.Path:
				failures = append(failures, fmt.Errorf("%s of destructive.yaml names %s as %s %s, but it is %s %s", list, key, m.Method, m.Path, o.Method, o.Path))
			case o.Method == "DELETE":
				failures = append(failures, fmt.Errorf("%s of destructive.yaml names %s, a DELETE, which is destructive already", list, key))
			default:
				listed[key] = true
			}
		}
		return listed
	}
	destructive, reviewed := check("destructive", marks.Destructive), check("reviewed", marks.Reviewed)
	marked := make([]operation.Operation, len(found))
	for i, o := range found {
		key := o.Group + " " + o.ID
		if destructive[key] && reviewed[key] {
			failures = append(failures, fmt.Errorf("%s is in both lists of destructive.yaml", key))
		}
		o.Destructive = o.Method == "DELETE" || destructive[key]
		if !o.Destructive && !reviewed[key] && o.Method != "GET" && o.Method != "HEAD" && sounds(o.Verb) {
			failures = append(failures, fmt.Errorf("%s (%s %s) has the verb %q: decide in destructive.yaml whether it is destructive or reviewed",
				key, o.Method, o.Path, o.Verb))
		}
		marked[i] = o
	}
	return marked, failures
}

// sounds reports a verb with a word that may mean harm.
func sounds(verb string) bool {
	return slices.ContainsFunc(strings.Split(verb, "-"), func(word string) bool { return slices.Contains(suspiciousWords, word) })
}
