package output

import (
	"cmp"
	"fmt"
	"math/big"
	"reflect"
)

// comparisons replaces the template comparison functions. JSON has one kind of number, but a value
// arrives as an integer or a decimal depending on how it happens to be written, and the built-in
// functions refuse to compare the two.
func comparisons() map[string]any {
	return map[string]any{
		"eq": equalAny,
		"ne": func(a, b any) (bool, error) {
			same, err := equal(a, b)
			return !same, err
		},
		"lt": func(a, b any) (bool, error) { return ordered(a, b, func(c int) bool { return c < 0 }) },
		"le": func(a, b any) (bool, error) { return ordered(a, b, func(c int) bool { return c <= 0 }) },
		"gt": func(a, b any) (bool, error) { return ordered(a, b, func(c int) bool { return c > 0 }) },
		"ge": func(a, b any) (bool, error) { return ordered(a, b, func(c int) bool { return c >= 0 }) },
	}
}

// equalAny reports whether a equals any of the others, like the built-in eq.
func equalAny(a any, others ...any) (bool, error) {
	if len(others) == 0 {
		return false, fmt.Errorf("eq needs at least two arguments")
	}
	for _, other := range others {
		same, err := equal(a, other)
		if err != nil || same {
			return same, err
		}
	}
	return false, nil
}

func equal(a, b any) (bool, error) {
	if a == nil || b == nil {
		return a == nil && b == nil, nil
	}
	if x, y, ok := numbers(a, b); ok {
		return x.Cmp(y) == 0, nil
	}
	kind := reflect.TypeOf(a).Kind()
	if kind != reflect.TypeOf(b).Kind() || (kind != reflect.String && kind != reflect.Bool) {
		return false, fmt.Errorf("cannot compare %T with %T", a, b)
	}
	return a == b, nil
}

func ordered(a, b any, holds func(int) bool) (bool, error) {
	if x, y, ok := numbers(a, b); ok {
		return holds(x.Cmp(y)), nil
	}
	x, xIsString := a.(string)
	y, yIsString := b.(string)
	if xIsString && yIsString {
		return holds(cmp.Compare(x, y)), nil
	}
	return false, fmt.Errorf("cannot order %T and %T", a, b)
}

func numbers(a, b any) (*big.Rat, *big.Rat, bool) {
	x, y := rational(a), rational(b)
	return x, y, x != nil && y != nil
}

// rational returns the exact value of a number, or nil for anything else.
func rational(value any) *big.Rat {
	if huge, ok := value.(*big.Int); ok {
		return new(big.Rat).SetInt(huge)
	}
	v := reflect.ValueOf(value)
	switch {
	case v.CanInt():
		return new(big.Rat).SetInt64(v.Int())
	case v.CanUint():
		return new(big.Rat).SetInt(new(big.Int).SetUint64(v.Uint()))
	case v.CanFloat():
		// SetFloat64 returns nil for infinities and NaN.
		return new(big.Rat).SetFloat64(v.Float())
	default:
		return nil
	}
}
