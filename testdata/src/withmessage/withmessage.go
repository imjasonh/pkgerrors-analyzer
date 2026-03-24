package withmessage

import "github.com/pkg/errors"

func example() {
	var err error

	_ = errors.WithMessage(err, "context") // want `use fmt.Errorf with %w instead of pkg/errors.WithMessage`

	_ = errors.WithMessagef(err, "context %d", 42) // want `use fmt.Errorf with %w instead of pkg/errors.WithMessagef`
}
