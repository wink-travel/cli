package cmd

import (
	"cmp"
	"context"
	"fmt"
	"strings"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/config"
	"github.com/wink-travel/cli/internal/credential"
)

var environments = []string{"prod", "staging", "local"}

// loginPlan is where a login goes.
type loginPlan struct {
	name string
	// stored is the profile as it was when the login began.
	stored   config.Profile
	settings config.Settings
	// claim is set when an unused profile takes the environment of this login.
	claim bool
}

// planLogin chooses the profile and environment of a login. A profile in use for one environment is
// never given a login for another.
func planLogin(ctx context.Context, f config.File, in config.Inputs, store *credential.Store) (loginPlan, error) {
	name, stored, err := config.Selected(f, in)
	if err != nil {
		return loginPlan{}, err
	}
	settings, err := config.Resolve(f, in)
	if err != nil {
		return loginPlan{}, err
	}
	plan := loginPlan{name: name, stored: stored, settings: settings}
	profileEnv := cmp.Or(stored.Env, config.DefaultEnv)
	if settings.Env == profileEnv {
		return plan, nil
	}
	// Only the flag can claim a profile: a variable left in a shell must not change one for good.
	if in.Env == "" {
		return loginPlan{}, clierr.Usagef("WINK_ENV is %s but profile %q is for %s: to log in to %s, pass --env %s or choose another profile",
			settings.Env, name, profileEnv, settings.Env, settings.Env)
	}
	unused, err := isUnused(ctx, stored, store)
	if err != nil {
		return loginPlan{}, uncheckable(name, stored.ID, err, store)
	}
	if !unused {
		return loginPlan{}, clierr.Usagef("profile %q is for %s. For %s, use a profile of its own: %s", name, profileEnv, settings.Env,
			otherProfile(f, settings.Env))
	}
	plan.claim = true
	return plan, nil
}

// otherProfile says how to get a profile for env.
func otherProfile(f config.File, env string) string {
	if p, ok := f.Get(env); ok && cmp.Or(p.Env, config.DefaultEnv) == env {
		return "wink auth login --profile " + env
	}
	name := env
	for _, taken := f.Get(name); taken; _, taken = f.Get(name) {
		name += "-2"
	}
	return "wink config configurations create " + name + " --env " + env + ", then wink auth login --profile " + name
}

// isUnused reports a profile that nothing ties to its environment.
func isUnused(ctx context.Context, p config.Profile, store *credential.Store) (bool, error) {
	if p.Env != "" || p.Account != "" || p.APIHost != "" || p.IntegrationsHost != "" || p.IAMHost != "" {
		return false, nil
	}
	_, found, err := store.Inspect(ctx, p.ID)
	return !found, err
}

// stillAllowed reports whether the profile, as it is now, may still be given the login that was
// planned: it is the same one, for the same environment and hosts. Settings with no bearing on the
// login may have changed.
func (p loginPlan) stillAllowed(now config.Profile, store *credential.Store) bool {
	was := p.stored
	// A profile without an id is given one by any config write; that alone is no change, as long as no
	// login has been stored under it.
	sameID := now.ID == was.ID || was.ID == "" && store.Protection(now.ID) == ""
	same := sameID && cmp.Or(now.Env, config.DefaultEnv) == cmp.Or(was.Env, config.DefaultEnv) &&
		now.APIHost == was.APIHost && now.IntegrationsHost == was.IntegrationsHost && now.IAMHost == was.IAMHost
	// A claimed profile was unused, and must still be.
	return same && (!p.claim || now.Env == "" && now.Account == "")
}

// uncheckable is the answer to a stored login wink cannot read, and so cannot check before
// replacing it.
func uncheckable(profile, id string, cause error, store *credential.Store) error {
	return &clierr.Error{Code: clierr.General, Title: "Login failed", Detail: fmt.Sprintf(
		"profile %q holds a login wink cannot check before replacing it (%v): use another profile, or %s",
		profile, cause, store.Remains(id))}
}

// checkCustomHosts stops a token of a Wink sign-in server from going to servers that are not its
// own, which nothing on the approval page would show.
func checkCustomHosts(hosts config.Hosts) error {
	for _, env := range environments {
		own := config.Preset(env)
		if hosts.IAM != own.IAM || hosts == own {
			continue
		}
		var foreign []string
		if hosts.API != own.API {
			foreign = append(foreign, hosts.API)
		}
		if hosts.Integrations != own.Integrations {
			foreign = append(foreign, hosts.Integrations)
		}
		return clierr.Usagef("you would sign in at %s and the login would be sent to %s, not to the hosts of %s: pass --allow-custom-hosts if that is meant",
			hosts.IAM, strings.Join(foreign, " and "), env)
	}
	return nil
}
