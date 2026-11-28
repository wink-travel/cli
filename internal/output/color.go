package output

const (
	bold  = "\x1b[1m"
	reset = "\x1b[0m"
)

// colorEnabled follows --no-color, then NO_COLOR, then CLICOLOR_FORCE, then the destination.
func colorEnabled(out IO, o Options) bool {
	if o.NoColor || out.Getenv("NO_COLOR") != "" {
		return false
	}
	if force := out.Getenv("CLICOLOR_FORCE"); force != "" && force != "0" {
		return true
	}
	return out.TTY
}
