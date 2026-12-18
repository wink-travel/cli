# Sourced by the Bamboo build scripts: "CI_CHANNEL=<staging|production> . scripts/ci-env.sh". The channel is a
# variable, not an argument: the agent's sh is dash, which does not pass arguments to a sourced file. An argument
# still works under bash.
# The agent runs non-login shells, and its own Go settings must not leak into the build. Caches
# live outside the checkout, apart from other projects and apart between staging and production.
channel=${1:-${CI_CHANNEL:-}}
channel=${channel:?usage: CI_CHANNEL=<staging|production> . scripts/ci-env.sh}
cache="$HOME/.cache/wink-cli/$channel"

export PATH="/opt/homebrew/bin:/usr/local/go/bin:$PATH"
export GOENV=off
export GOFLAGS=
export GOTOOLCHAIN=auto
export GOPATH="$cache/gopath"
export GOMODCACHE="$cache/gopath/pkg/mod"
export GOCACHE="$cache/build"
export GOLANGCI_LINT_CACHE="$cache/golangci-lint"
