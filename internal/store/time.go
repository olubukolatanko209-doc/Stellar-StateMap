package store

import (
	"fmt"
	"time"
)

// parseTimeLayout tries to parse s with the given layout, returning an error
// on failure. This is a thin wrapper to allow format-fallback loops.
func parseTimeLayout(layout, s string) (time.Time, error) {
	t, err := time.Parse(layout, s)
	if err != nil {
		return time.Time{}, fmt.Errorf("store: parse time %q with layout %q: %w", s, layout, err)
	}
	return t, nil
}
