package cmd

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/account"
	"github.com/wink-travel/cli/internal/api"
	"github.com/wink-travel/cli/internal/auth"
	"github.com/wink-travel/cli/internal/config"
	"github.com/wink-travel/cli/internal/credential"
	"github.com/wink-travel/cli/internal/output"
	"github.com/wink-travel/cli/internal/version"
)

// completionLimit is the most a completion waits, for the keychain and the platform together.
const completionLimit = time.Second

// noFiles keeps the shell from offering file names where none are meant.
const noFiles = cobra.ShellCompDirectiveNoFileComp

// completeValues offers values for the option name of command. The option was declared by the
// caller, so registering cannot fail.
func completeValues(command *cobra.Command, name string, values ...string) {
	_ = command.RegisterFlagCompletionFunc(name, cobra.FixedCompletions(values, noFiles))
}

// completeGlobalFlags completes the values of the flags that every command accepts.
func completeGlobalFlags(info version.Info, s *session, root *cobra.Command) {
	completeValues(root, "env", environments...)
	completeValues(root, "output", string(output.JSON), string(output.YAML), string(output.Table), string(output.Text))
	// Both flags are declared on the root, so registering cannot fail.
	_ = root.RegisterFlagCompletionFunc("profile", func(_ *cobra.Command, _ []string, _ string) ([]string, cobra.ShellCompDirective) {
		return s.profileNames(), noFiles
	})
	_ = root.RegisterFlagCompletionFunc("account", func(cmd *cobra.Command, _ []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return s.completeAccounts(cmd, info, toComplete), noFiles
	})
}

// profileNames are the profiles of the config file, or none when it cannot be read.
func (s *session) profileNames() []string {
	file, err := config.Load(configPath(s.streams))
	if err != nil {
		return nil
	}
	return file.Names()
}

// completeProfileArgument completes the name that "config configurations" commands take.
func completeProfileArgument(s *session) cobra.CompletionFunc {
	return func(_ *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
		if len(args) > 0 {
			return nil, noFiles
		}
		return s.profileNames(), noFiles
	}
}

// completeSetting completes the arguments of "config set", "get" and "unset": the key and, for
// "set", the value of a key that has a fixed list of them.
func completeSetting(withValue bool) cobra.CompletionFunc {
	return func(_ *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
		switch {
		case len(args) == 0:
			return config.Keys(), noFiles
		case len(args) == 1 && withValue && args[0] == "env":
			return environments, noFiles
		case len(args) == 1 && withValue && args[0] == "output":
			return output.Formats(), noFiles
		}
		return nil, noFiles
	}
}

// completeAccountArgument completes the one argument of "account select" and "account get".
func completeAccountArgument(info version.Info, s *session) cobra.CompletionFunc {
	return func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) > 0 {
			return nil, noFiles
		}
		return s.completeAccounts(cmd, info, toComplete), noFiles
	}
}

// completeAccounts offers the accounts of the login of the profile, each by its uniqueId, or by its
// id when that is what is being typed or the uniqueId will not do. Whatever goes wrong, there is
// nothing to offer and nothing is said.
func (s *session) completeAccounts(cmd *cobra.Command, info version.Info, toComplete string) []string {
	entries := s.cachedAccounts(cmd, info)
	// meant is the accounts that each uniqueId or name stands for, as "account select" reads them.
	meant := map[string]map[string]bool{}
	for _, e := range entries {
		for _, value := range []string{e.UniqueID, e.Name} {
			value = strings.ToLower(value)
			if meant[value] == nil {
				meant[value] = map[string]bool{}
			}
			meant[value][strings.ToLower(e.ID)] = true
		}
	}
	var offered []string
	seen := map[string]bool{}
	for _, e := range entries {
		if seen[strings.ToLower(e.ID)] {
			continue
		}
		seen[strings.ToLower(e.ID)] = true
		word := e.ID
		if shellWord.MatchString(e.UniqueID) && len(meant[strings.ToLower(e.UniqueID)]) == 1 &&
			(hasPrefixFold(e.UniqueID, toComplete) || !hasPrefixFold(e.ID, toComplete)) {
			word = e.UniqueID
		}
		offered = append(offered, cobra.CompletionWithDesc(word, description(e.Name)))
	}
	return offered
}

// shellWord is what a shell takes as it is. The platform's text is offered only in this form.
var shellWord = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

func hasPrefixFold(s, prefix string) bool {
	return strings.HasPrefix(strings.ToLower(s), strings.ToLower(prefix))
}

// description makes a name safe to show beside a completion. The bash script of cobra cuts all it
// is given at the first colon, so there is none.
func description(name string) string {
	return strings.ReplaceAll(output.Sanitize(name), ":", " ")
}

// cachedAccounts are the accounts from the cache of the profile, filled from the platform when it is
// stale. There are none without a stored login: a credential of the environment may be anyone's, so
// it has no cache, and a machine client would have to be signed in first.
func (s *session) cachedAccounts(cmd *cobra.Command, info version.Info) []account.CachedEntry {
	file, err := config.Load(configPath(s.streams))
	if err != nil || envCredentialName(s.streams.Getenv) != "" {
		return nil
	}
	settings, err := config.Resolve(file, inputs(cmd, s.streams.Getenv))
	if err != nil || settings.LoginID == "" {
		return nil
	}
	// The store of its own: a warning would end up in the middle of the line being typed.
	store := credential.NewStore(credential.Options{
		Dir:     credential.Dir(runtime.GOOS, s.streams.Getenv),
		Keyring: systemKeyring(runtime.GOOS, s.streams.Getenv),
	})
	if !store.Stored(settings.LoginID) {
		return nil
	}
	path := accountCachePath(s.streams, settings.Profile)
	if path != "" {
		if cached, ok := account.ReadCache(path, settings.LoginID, settings.Hosts, time.Now()); ok {
			return cached.List
		}
	}
	ctx, cancel := context.WithTimeout(cmd.Context(), completionLimit)
	defer cancel()
	// The login is only read. Renewing it takes longer than a completion may, and an exchange cut
	// short can lose the login.
	login, err := store.Load(ctx, settings.LoginID, settings.Hosts)
	if err != nil || !login.Expiry.After(time.Now()) {
		return nil
	}
	client := api.New(api.Options{
		Hosts: settings.Hosts, Version: info.Version, Timeout: completionLimit,
		Tokens: auth.NewStaticSource(login.AccessToken.Reveal()),
	})
	accounts, err := account.List(ctx, client, "")
	if err != nil {
		if path != "" {
			_ = account.NewBackoff(settings.LoginID, settings.Hosts, time.Now()).Write(path)
		}
		return nil
	}
	fresh := account.NewCache(settings.LoginID, settings.Hosts, time.Now(), accounts)
	if path != "" {
		// Without a cache the next completion asks again, which is all that is lost.
		_ = fresh.Write(path)
	}
	return fresh.List
}

// accountCachePath is the cache of the profile, or "" when there is nowhere to keep it.
func accountCachePath(streams output.IO, profile string) string {
	path := configPath(streams)
	if path == "" {
		return ""
	}
	return account.CachePath(filepath.Dir(path), profile)
}

// forgetAccounts removes the cached account names of a profile that is signed out or deleted. They
// are never offered without its login, so a failure leaves nothing that could be used.
func forgetAccounts(streams output.IO, profile string) {
	if path := accountCachePath(streams, profile); path != "" && config.ValidateName(profile) == nil {
		_ = os.Remove(path)
	}
}
