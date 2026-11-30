package specs

import (
	"maps"
	"slices"
)

// Move is an operation that is still there under another name or in another place.
type Move struct{ From, To Operation }

// Change is what became of the operations of one group.
type Change struct {
	Group          string
	Added, Removed []Operation
	Renamed, Moved []Move
}

// Compare returns the groups whose operations differ, by name.
func Compare(was, now map[string]Spec) []Change {
	names := slices.Collect(maps.Keys(was))
	for name := range now {
		if _, known := was[name]; !known {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	var changes []Change
	for _, name := range names {
		c := compareGroup(name, listed(was[name]), listed(now[name]))
		if len(c.Added)+len(c.Removed)+len(c.Renamed)+len(c.Moved) > 0 {
			changes = append(changes, c)
		}
	}
	return changes
}

// listed is everything of a spec to compare, with events told apart from paths.
func listed(s Spec) []Operation {
	all := slices.Clone(s.Operations)
	for _, event := range s.Events {
		event.Path = "webhook " + event.Path
		all = append(all, event)
	}
	return all
}

func place(o Operation) string { return o.Method + " " + o.Path }

// index finds operations by where they are and by their id.
func index(operations []Operation) (byWhere, byID map[string]Operation) {
	byWhere, byID = map[string]Operation{}, map[string]Operation{}
	for _, o := range operations {
		byWhere[place(o)], byID[o.ID] = o, o
	}
	return byWhere, byID
}

// compareGroup takes an operation to have moved when its id left one place, now empty, for another
// that was empty before.
func compareGroup(name string, was, now []Operation) Change {
	c := Change{Group: name}
	oldAt, oldByID := index(was)
	newAt, newByID := index(now)
	moved := func(from, to Operation) bool {
		_, stillThere := newAt[place(from)]
		_, wasTaken := oldAt[place(to)]
		return !stillThere && !wasTaken
	}
	for _, o := range now {
		if earlier, ok := oldAt[place(o)]; ok {
			if earlier.ID != o.ID {
				c.Renamed = append(c.Renamed, Move{earlier, o})
			}
		} else if from, ok := oldByID[o.ID]; ok && moved(from, o) {
			c.Moved = append(c.Moved, Move{from, o})
		} else {
			c.Added = append(c.Added, o)
		}
	}
	for _, o := range was {
		if _, ok := newAt[place(o)]; ok {
			continue
		}
		if to, ok := newByID[o.ID]; ok && moved(o, to) {
			continue
		}
		c.Removed = append(c.Removed, o)
	}
	return c
}
