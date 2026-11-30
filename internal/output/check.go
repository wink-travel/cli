package output

import "io"

// Check reports what is wrong with the options before there is any data: the flags, and a --jq or
// --template that cannot be read. A command that changes something calls it first.
func Check(o Options) error {
	if err := Validate(o); err != nil {
		return err
	}
	if o.JQ != "" {
		if _, err := compileJQ(o.JQ); err != nil {
			return err
		}
	}
	if o.Template != "" {
		if _, err := parseTemplate(o.Template); err != nil {
			return err
		}
	}
	return nil
}

// Terminal returns a writer that drops what could act on a terminal and keeps newlines and tabs.
// Each Write must hold whole characters.
func Terminal(w io.Writer) io.Writer { return terminalWriter{w} }
