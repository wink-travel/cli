// Package operation describes the platform operations that have a command. The table of them is
// written by "make generate", and package cmd turns it into commands.
package operation

// Host is the server an operation's spec names.
type Host string

// The servers of the specs.
const (
	API          Host = "api"
	Integrations Host = "integrations"
)

// Param is a path parameter a person gives: its name in the path, and what it is called as a flag or
// an argument.
type Param struct{ Name, Label string }

// Operation is one command: "wink <Group> <Resource> <Verb>".
type Operation struct {
	// Resource is the operation's tag without the words that Group says already, and empty when
	// nothing is left.
	Group, Resource, Verb string
	// Path is the path of the spec, with {names} for its parameters.
	ID, Method, Path string
	Short, Long      string
	Host             Host
	// Account is the path parameter filled from the account in force, or empty.
	Account string
	// Positional is the zero value when the command takes no argument.
	Positional Param
	// PositionalIsAccount marks an argument that must be the id of an account.
	PositionalIsAccount bool
	// Flags are the required flags, in the order of the path.
	Flags []Param
	// Body marks a required request body, and Upload a multipart one.
	Body, Upload bool
	// Query are the names of the required query parameters.
	Query      []string
	Deprecated bool
}
