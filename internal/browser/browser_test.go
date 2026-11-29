package browser

import (
	"errors"
	"os"
	"slices"
	"testing"
)

func lookup(values map[string]string) func(string) (string, bool) {
	return func(name string) (string, bool) {
		value, ok := values[name]
		return value, ok
	}
}

const address = "https://iam.test/activate?user_code=AB&x=$(touch+/tmp/x);y"

func TestCommand(t *testing.T) {
	tests := []struct {
		goos   string
		vars   map[string]string
		url    string
		name   string
		args   []string
		wanted bool
	}{
		{"darwin", nil, address, "open", []string{address}, true},
		{"linux", nil, address, "xdg-open", []string{address}, true},
		{"windows", nil, address, "rundll32", []string{"url.dll,FileProtocolHandler", address}, true},
		// BROWSER names one program: it is not split into words or given to a shell.
		{"linux", map[string]string{"BROWSER": "/opt/my browser --flag; rm"}, address, "/opt/my browser --flag; rm", []string{address}, true},
		{"darwin", map[string]string{"BROWSER": ""}, address, "", nil, false},
		{"linux", nil, "file:///etc/passwd", "", nil, false},
		{"linux", nil, "-oProxyCommand=x", "", nil, false},
		{"linux", nil, "javascript:alert(1)", "", nil, false},
		{"linux", nil, "http://localhost:9000/activate", "xdg-open", []string{"http://localhost:9000/activate"}, true},
		{"plan9", nil, address, "xdg-open", []string{address}, true},
	}
	for _, tt := range tests {
		name, args, ok := Command(tt.goos, lookup(tt.vars), tt.url)
		if ok != tt.wanted || name != tt.name || !slices.Equal(args, tt.args) {
			t.Errorf("%s %v %q: %q %q %v", tt.goos, tt.vars, tt.url, name, args, ok)
		}
	}
}

func TestOpen(t *testing.T) {
	var started []string
	start := func(name string, args ...string) error {
		started = append(started, name)
		return nil
	}
	if err := Open("darwin", lookup(nil), address, start); err != nil || !slices.Equal(started, []string{"open"}) {
		t.Errorf("%v, %v", started, err)
	}
	if err := Open("darwin", lookup(map[string]string{"BROWSER": ""}), address, start); err != nil || len(started) != 1 {
		t.Errorf("%v, %v", started, err)
	}
	broken := errors.New("no such program")
	if err := Open("linux", lookup(nil), address, func(string, ...string) error { return broken }); !errors.Is(err, broken) {
		t.Errorf("%v", err)
	}
}

func TestStart(t *testing.T) {
	if err := Start("/nonexistent/browser", address); err == nil {
		t.Error("no error for a missing program")
	}
	// The test binary stands for a browser; it is asked to list nothing and exit.
	if err := Start(os.Args[0], "-test.list=^$"); err != nil {
		t.Error(err)
	}
}
