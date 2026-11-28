# Sourced by the Bamboo build scripts: ". scripts/ci-env.sh <staging|production>".
# The agent runs non-login shells, and its own Go settings must not leak into the build. Caches
# live outside the checkout, apart from other projects and apart between staging and production.
channel=${1:?usage: . scripts/ci-env.sh <staging|production>}
cache="$HOME/.cache/wink-cli/$channel"

export PATH="/opt/homebrew/bin:/usr/local/go/bin:$PATH"
export GOENV=off
export GOFLAGS=
export GOTOOLCHAIN=auto
export GOPATH="$cache/gopath"
export GOMODCACHE="$cache/gopath/pkg/mod"
export GOCACHE="$cache/build"
export GOLANGCI_LINT_CACHE="$cache/golangci-lint"
