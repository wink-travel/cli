package version

import (
	"runtime/debug"
	"testing"
)

func TestResolve(t *testing.T) {
	vcs := &debug.BuildInfo{
		Main: debug.Module{Version: "(devel)"},
		Settings: []debug.BuildSetting{
			{Key: "vcs.revision", Value: "abc123"},
			{Key: "vcs.time", Value: "2026-11-28T00:00:00Z"},
		},
	}
	installed := &debug.BuildInfo{Main: debug.Module{Version: "v0.0.0-20261128000000-abc123abc123"}}
	dirty := &debug.BuildInfo{
		Settings: []debug.BuildSetting{
			{Key: "vcs.revision", Value: "abc123"},
			{Key: "vcs.modified", Value: "true"},
		},
	}

	tests := []struct {
		name    string
		stamped Info
		build   *debug.BuildInfo
		want    Info
	}{
		{
			name:    "ldflags win over build info",
			stamped: Info{Version: "1.2.3", Commit: "fff", Date: "today"},
			build:   vcs,
			want:    Info{Version: "1.2.3", Commit: "fff", Date: "today"},
		},
		{
			name:  "local build reads VCS settings",
			build: vcs,
			want:  Info{Version: "dev", Commit: "abc123", Date: "2026-11-28T00:00:00Z"},
		},
		{
			name:  "go install reports the module version",
			build: installed,
			want:  Info{Version: "0.0.0-20261128000000-abc123abc123", Commit: "unknown", Date: "unknown"},
		},
		{
			name:  "modified tree is marked",
			build: dirty,
			want:  Info{Version: "dev", Commit: "abc123-dirty", Date: "unknown"},
		},
		{
			name: "no build info",
			want: Info{Version: "dev", Commit: "unknown", Date: "unknown"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resolve(tt.stamped, tt.build); got != tt.want {
				t.Errorf("resolve() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestGetUsesStampedValues(t *testing.T) {
	version, commit, date = "9.9.9", "c0ffee", "now"
	t.Cleanup(func() { version, commit, date = "", "", "" })

	want := Info{Version: "9.9.9", Commit: "c0ffee", Date: "now"}
	if got := Get(); got != want {
		t.Errorf("Get() = %+v, want %+v", got, want)
	}
}

func TestString(t *testing.T) {
	got := Info{Version: "1.2.3", Commit: "abc", Date: "today"}.String()
	want := "wink 1.2.3 (commit abc, built today)"
	if got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}
