package errorf

import "github.com/pkg/errors"

func example() {
	_ = errors.Errorf("failed: %d", 42) // want `use fmt.Errorf instead of pkg/errors.Errorf`
}
