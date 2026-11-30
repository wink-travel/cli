package specs

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Summary describes the changes in Markdown. Everything from a spec is in code spans, so that
// nothing in it can mention anybody.
func Summary(oldVersion, newVersion string, changes []Change) string {
	var out strings.Builder
	if oldVersion == "" {
		fmt.Fprintf(&out, "API specs %s.\n", newVersion)
	} else {
		fmt.Fprintf(&out, "API specs %s → %s.\n", oldVersion, newVersion)
		if older(newVersion, oldVersion) {
			out.WriteString("\n**This is older than the committed version.**\n")
		}
	}
	if len(changes) == 0 {
		out.WriteString("\nNo operations were added, removed, renamed or moved.\n")
	}
	for _, c := range changes {
		fmt.Fprintf(&out, "\n### %s\n", c.Group)
		list(&out, "Added", c.Added, whole)
		list(&out, "Removed", c.Removed, whole)
		list(&out, "Renamed", c.Renamed, func(m Move) string {
			return fmt.Sprintf("`%s`: `%s` → `%s`", place(m.From), m.From.ID, m.To.ID)
		})
		list(&out, "Moved", c.Moved, func(m Move) string {
			return fmt.Sprintf("`%s`: `%s` → `%s`", m.From.ID, place(m.From), place(m.To))
		})
	}
	return out.String()
}

func whole(o Operation) string { return fmt.Sprintf("`%s (%s)`", place(o), o.ID) }

func list[T any](out *strings.Builder, title string, items []T, line func(T) string) {
	if len(items) == 0 {
		return
	}
	fmt.Fprintf(out, "\n%s:\n", title)
	for _, item := range items {
		fmt.Fprintf(out, "- %s\n", line(item))
	}
}

// older compares versions by their dot-separated numbers; what follows a "-" or "+" is not looked at.
func older(a, b string) bool {
	numbers := func(version string) []int {
		core := version
		if i := strings.IndexAny(version, "-+"); i >= 0 {
			core = version[:i]
		}
		var result []int
		for _, part := range strings.Split(core, ".") {
			n, _ := strconv.Atoi(part)
			result = append(result, n)
		}
		return result
	}
	return cmp.Less(slices.Compare(numbers(a), numbers(b)), 0)
}
