package config

import (
	"reflect"
	"testing"
)

func TestPrecedence(t *testing.T) {
	staged := Profile{
		ID: id1, Env: "staging", Account: "acc-profile", Output: "table",
		APIHost: "https://api.profile.test", IntegrationsHost: "https://int.profile.test", IAMHost: "https://iam.profile.test",
	}
	file := File{Active: "staged", Profiles: map[string]Profile{"staged": staged, "bare": {ID: id2}}}
	stored := Hosts{staged.APIHost, staged.IntegrationsHost, staged.IAMHost}
	fromProfile := Settings{Profile: "staged", Env: "staging", Account: "acc-profile", ProfileEnv: "staging", Output: "table", Hosts: stored, LoginID: id1}
	// switched is what is left of the profile in another environment.
	switched := func(env string) Settings {
		return Settings{Profile: "staged", Env: env, ProfileEnv: "staging", Output: "table", Hosts: Preset(env)}
	}
	bare := Settings{Profile: "bare", Env: "prod", ProfileEnv: "prod", Hosts: Preset("prod"), LoginID: id2}
	with := func(s Settings, change func(*Settings)) Settings {
		change(&s)
		return s
	}

	tests := []struct {
		name string
		in   Inputs
		vars map[string]string
		want Settings
	}{
		{"active profile", Inputs{}, nil, fromProfile},
		{"empty variables count as unset", Inputs{}, map[string]string{"WINK_ENV": "", "WINK_ACCOUNT": "", "WINK_PROFILE": ""}, fromProfile},
		{"profile variable", Inputs{}, map[string]string{"WINK_PROFILE": "bare"}, bare},
		{"profile flag beats variable", Inputs{Profile: "staged"}, map[string]string{"WINK_PROFILE": "bare"}, fromProfile},
		{"env variable", Inputs{}, map[string]string{"WINK_ENV": "local"}, switched("local")},
		{"env flag beats variable", Inputs{Env: "prod"}, map[string]string{"WINK_ENV": "local"}, switched("prod")},
		{"the same env keeps everything", Inputs{Env: "staging"}, nil, fromProfile},
		{"a flag back to the profile's env keeps everything", Inputs{Env: "staging"}, map[string]string{"WINK_ENV": "local"}, fromProfile},
		{"an unset profile env is prod", Inputs{Profile: "bare", Env: "prod"}, nil, bare},
		{"account variable", Inputs{}, map[string]string{"WINK_ACCOUNT": "acc-var"},
			with(fromProfile, func(s *Settings) { s.Account = "acc-var" })},
		{"account flag beats variable", Inputs{Account: "acc-flag"}, map[string]string{"WINK_ACCOUNT": "acc-var"},
			with(fromProfile, func(s *Settings) { s.Account = "acc-flag" })},
		{"account variable survives a switch", Inputs{Env: "prod"}, map[string]string{"WINK_ACCOUNT": "acc-var"},
			with(switched("prod"), func(s *Settings) { s.Account = "acc-var" })},
		{"output variable", Inputs{}, map[string]string{"WINK_OUTPUT": "yaml"},
			with(fromProfile, func(s *Settings) { s.Output = "yaml" })},
		{"api host variable", Inputs{}, map[string]string{"WINK_API_HOST": "HTTPS://API.wink.travel:443/"},
			with(fromProfile, func(s *Settings) { s.Hosts.API = "https://api.wink.travel" })},
		{"integrations host variable", Inputs{}, map[string]string{"WINK_INTEGRATIONS_HOST": "https://int.var.test"},
			with(fromProfile, func(s *Settings) { s.Hosts.Integrations = "https://int.var.test" })},
		{"iam host variable", Inputs{}, map[string]string{"WINK_IAM_HOST": "https://iam.var.test"},
			with(fromProfile, func(s *Settings) { s.Hosts.IAM = "https://iam.var.test" })},
		{"host variable survives a switch", Inputs{Env: "local"}, map[string]string{"WINK_API_HOST": "https://api.var.test"},
			with(switched("local"), func(s *Settings) { s.Hosts.API = "https://api.var.test" })},
		{"nothing configured for the key", Inputs{Profile: "bare"}, nil, bare},
	}
	for _, tt := range tests {
		tt.in.Getenv = env(tt.vars)
		got, err := Resolve(file, tt.in)
		if err != nil || got != tt.want {
			t.Errorf("%s:\n got %+v, %v\nwant %+v", tt.name, got, err, tt.want)
		}
	}
}

func TestAnOverrideMayBeAName(t *testing.T) {
	const name = "Fake Hotel One"
	for _, in := range []Inputs{
		{Account: name, Getenv: env(nil)},
		{Getenv: env(map[string]string{"WINK_ACCOUNT": name})},
	} {
		got, err := Resolve(File{}, in)
		if err != nil || got.Account != name {
			t.Errorf("%q, %v", got.Account, err)
		}
	}
}

func TestResolveWithoutAFile(t *testing.T) {
	got, err := Resolve(File{}, Inputs{Getenv: env(nil)})
	want := Settings{Profile: "default", Env: "prod", ProfileEnv: "prod", Hosts: Preset("prod")}
	if err != nil || got != want {
		t.Errorf("%+v, %v", got, err)
	}
}

func TestResolveLeavesItsInputsAlone(t *testing.T) {
	file := File{Profiles: map[string]Profile{"default": {ID: id1, Account: "a"}}}
	before := File{Profiles: map[string]Profile{"default": {ID: id1, Account: "a"}}}
	if _, err := Resolve(file, Inputs{Env: "local", Getenv: env(nil)}); err != nil || !reflect.DeepEqual(file, before) {
		t.Errorf("%+v, %v", file, err)
	}
}

func TestResolveRejects(t *testing.T) {
	tests := []struct {
		in    Inputs
		vars  map[string]string
		parts []string
	}{
		{Inputs{Profile: "nope"}, nil, []string{"--profile", "nope", "default, work"}},
		{Inputs{}, map[string]string{"WINK_PROFILE": "nope"}, []string{"WINK_PROFILE", "nope"}},
		{Inputs{}, map[string]string{"WINK_ENV": "dev"}, []string{"WINK_ENV", "staging"}},
		{Inputs{Env: "dev"}, nil, []string{"--env", "staging"}},
		{Inputs{Account: "a\x01b"}, nil, []string{"--account"}},
		{Inputs{Account: "   "}, nil, []string{"--account", "blank"}},
		{Inputs{Account: "a\xffb"}, nil, []string{"--account"}},
		{Inputs{}, map[string]string{"WINK_API_HOST": "http://example.test"}, []string{"WINK_API_HOST"}},
		{Inputs{}, map[string]string{"WINK_INTEGRATIONS_HOST": "nope"}, []string{"WINK_INTEGRATIONS_HOST"}},
		{Inputs{}, map[string]string{"WINK_IAM_HOST": "nope"}, []string{"WINK_IAM_HOST"}},
		{Inputs{}, map[string]string{"WINK_OUTPUT": "xml"}, []string{"WINK_OUTPUT", "table"}},
	}
	for _, tt := range tests {
		tt.in.Getenv = env(tt.vars)
		_, err := Resolve(File{Profiles: map[string]Profile{"work": {}}}, tt.in)
		wantUsage(t, err, tt.parts...)
	}
}

func TestResolveDefersAnUnusableAccountVariable(t *testing.T) {
	file := File{Profiles: map[string]Profile{"default": {ID: id1, Account: "of-profile"}}}
	for value, part := range map[string]string{"   ": "blank", "a\x01b": "invalid account"} {
		got, err := Resolve(file, Inputs{Getenv: env(map[string]string{"WINK_ACCOUNT": value})})
		if err != nil || got.Account != "" {
			t.Errorf("%q: %q, %v", value, got.Account, err)
		}
		wantUsage(t, got.AccountErr, "WINK_ACCOUNT", part)
	}
	got, err := Resolve(file, Inputs{Account: "flag", Getenv: env(map[string]string{"WINK_ACCOUNT": "   "})})
	if err != nil || got.Account != "flag" || got.AccountErr != nil {
		t.Errorf("flag: %+v, %v", got, err)
	}
}

func TestConfiguredOutput(t *testing.T) {
	file := File{Active: "a", Profiles: map[string]Profile{"a": {Output: "table"}, "b": {Output: "yaml"}}}
	tests := []struct {
		profile string
		vars    map[string]string
		want    string
	}{
		{"", nil, "table"},
		{"b", nil, "yaml"},
		{"", map[string]string{"WINK_PROFILE": "b"}, "yaml"},
		{"", map[string]string{"WINK_OUTPUT": "text"}, "text"},
		{"nope", nil, ""},
		{"nope", map[string]string{"WINK_OUTPUT": "text"}, "text"},
	}
	for _, tt := range tests {
		got, err := ConfiguredOutput(file, Inputs{Profile: tt.profile, Getenv: env(tt.vars)})
		if err != nil || got != tt.want {
			t.Errorf("%+v: %q, %v", tt, got, err)
		}
	}
	_, err := ConfiguredOutput(file, Inputs{Getenv: env(map[string]string{"WINK_OUTPUT": "xml"})})
	wantUsage(t, err, "WINK_OUTPUT")
}
