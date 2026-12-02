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

// Kind is what a query parameter holds.
type Kind string

// The kinds of query parameter that the specs have.
const (
	Text     Kind = "text"
	Integer  Kind = "integer"
	Boolean  Kind = "boolean"
	List     Kind = "list"
	Date     Kind = "date"
	DateTime Kind = "date-time"
)

// Query is a query parameter, offered as the option --Label.
type Query struct {
	Name, Label string
	Kind        Kind
	Required    bool
	// Values are the allowed values in the spec's spelling, or none when any is allowed.
	Values []string
}

// Body is what an operation takes as a JSON body.
type Body int

// An operation takes no body, one that may be left out, or one that must be given.
const (
	NoBody Body = iota
	OptionalBody
	RequiredBody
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
	// Body is the JSON body, and Upload marks a multipart one, which excludes a JSON body.
	Body   Body
	Upload bool
	// Query are the query parameters, in the order of the spec.
	Query      []Query
	Deprecated bool
	// Destructive marks an operation that asks before it is sent: every DELETE, and those that
	// destructive.yaml names.
	Destructive bool
	// IfMatch marks an operation that takes the header If-Match, offered as --if-match.
	IfMatch bool
	// Paged marks an operation whose answer is a page of a list, which --paginate follows.
	Paged bool
	// Columns are the fields of an item of the answer that a table shows by default, in order.
	Columns []string
}
