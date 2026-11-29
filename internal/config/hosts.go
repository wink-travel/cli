package config

import (
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/wink-travel/cli/internal/clierr"
)

// Hosts are the servers of one environment.
type Hosts struct {
	API          string `json:"api"`
	Integrations string `json:"integrations"`
	IAM          string `json:"iam"`
}

// The environments, and the names used when nothing is chosen.
const (
	DefaultEnv     = "prod"
	DefaultProfile = "default"
)

var envs = []string{"prod", "staging", "local"}

// Preset returns the hosts of env, which must be one of the environments.
func Preset(env string) Hosts {
	switch env {
	case "staging":
		return Hosts{"https://staging-api.wink.travel", "https://staging-integrations.wink.travel", "https://staging-iam.wink.travel"}
	case "local":
		return Hosts{"https://dev-api.wink.travel:8443", "https://dev-integrations.wink.travel:8445", "https://dev-iam.wink.travel:9000"}
	default:
		return Hosts{"https://api.wink.travel", "https://integrations.wink.travel", "https://iam.wink.travel"}
	}
}

// hostName is a DNS name or IPv4 address, already in lower case.
var hostName = regexp.MustCompile(`^[a-z0-9_-]+(\.[a-z0-9_-]+)*$`)

// errHost never repeats the value, which may hold a password.
func errHost() error {
	return clierr.Usagef("invalid host: use https://host[:port] (http only for localhost or a loopback address)")
}

// CanonicalHost checks a host URL and returns the one way of writing it, so that hosts compare
// exactly: lower-case scheme and name, no default port, no trailing slash.
func CanonicalHost(raw string) (string, error) {
	// None of these belongs in a host URL, and url.Parse is lenient about some of them.
	if strings.ContainsFunc(raw, func(r rune) bool { return r <= ' ' || r > '~' }) || strings.ContainsAny(raw, "?#@%\\") {
		return "", errHost()
	}
	u, err := url.Parse(raw)
	if err != nil || u.Opaque != "" || u.Path != "" && u.Path != "/" || strings.HasSuffix(u.Host, ":") {
		return "", errHost()
	}
	name, loopback, ok := canonicalName(strings.ToLower(u.Hostname()))
	if !ok || u.Scheme != "https" && (u.Scheme != "http" || !loopback) {
		return "", errHost()
	}
	port, ok := canonicalPort(u.Scheme, u.Port())
	if !ok {
		return "", errHost()
	}
	return u.Scheme + "://" + name + port, nil
}

func canonicalName(name string) (canonical string, loopback, ok bool) {
	address, err := netip.ParseAddr(name)
	switch {
	case err == nil && address.Is6():
		return "[" + address.String() + "]", address.IsLoopback(), true
	case err == nil:
		return name, address.IsLoopback(), true
	default:
		return name, name == "localhost", hostName.MatchString(name)
	}
}

// canonicalPort returns ":port", or "" for the default of the scheme.
func canonicalPort(scheme, port string) (string, bool) {
	if port == "" {
		return "", true
	}
	number, err := strconv.Atoi(port)
	if err != nil || number < 1 || number > 65535 {
		return "", false
	}
	if scheme == "https" && number == 443 || scheme == "http" && number == 80 {
		return "", true
	}
	return ":" + strconv.Itoa(number), true
}
