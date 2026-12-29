// Package operation describes the platform operations that have a command. The table of them is
// written by "make generate", and package cmd turns it into commands.
package operation

import "strings"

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
	// Number is a field of a body that may have a fraction; no query parameter is one.
	Number Kind = "number"
)

// Query is a query parameter, offered as the option --Label.
type Query struct {
	Name, Label string
	Kind        Kind
	Required    bool
	// Values are the allowed values in the spec's spelling, or none when any is allowed.
	Values []string
}

// Field is a plain field of a JSON body, offered as the option --Label.
type Field struct {
	Name, Label string
	Kind        Kind
	// Values are the allowed values in the spec's spelling, or none when any is allowed.
	Values []string
}

// Shape is the structure of a body field that has no option: Schema is a JSON Schema of its value.
type Shape struct{ Name, Schema string }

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

// Words are the words that run the command after "wink", such as "extranet activity create".
func (o Operation) Words() string {
	words := []string{o.Group}
	if o.Resource != "" {
		words = append(words, o.Resource)
	}
	return strings.Join(append(words, o.Verb), " ")
}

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
	// Part is the name of the one file part of an upload, and Parts says that it takes a list of files.
	Part  string
	Parts bool
	// Query are the query parameters, in the order of the spec.
	Query      []Query
	Deprecated bool
	// Tools are the names of the MCP tools that the operation stands for, sorted.
	Tools []string
	// Destructive marks an operation that asks before it is sent: every DELETE, and those that
	// destructive.yaml names.
	Destructive bool
	// IfMatch marks an operation that takes the header If-Match, offered as --if-match.
	IfMatch bool
	// Paged marks an operation whose answer is a page of a list, which --paginate follows.
	Paged bool
	// NestedPage marks a Paged answer that holds its page as "page", next to other members.
	NestedPage bool
	// Columns are the fields of an item of the answer that a table shows by default, in order.
	Columns []string
	// Fields are the plain top-level fields of the JSON body that have an option, in the order of the spec.
	Fields []Field
	// Others are the other top-level names of the body: those that are not plain, and plain ones whose
	// option name was taken. They are reachable through --data only.
	Others []string
	// Shapes are the structures of those of Others that the spec describes, for "wink schema".
	Shapes []Shape
	// BodySchema is the JSON Schema of a body that is not an object, such as a list, for "wink schema".
	// Such a body has no Fields, Others or Shapes.
	BodySchema string
	// Required are the names the schema requires.
	Required []string
	// Nullable are those of Required that may be null: they must be given, and null is a value.
	Nullable []string
	// ItemsChecked marks a list body whose items are checked against BodySchema before they are sent: their
	// schema is a plain type, or an object that lists its properties, is closed, is not composed of others
	// and has no member that the platform fills in. A list body is always checked for being a list.
	ItemsChecked bool
	// Checked marks a body that is checked against its schema before it is sent: an object schema that
	// lists its properties and is not composed of others.
	Checked bool
}
