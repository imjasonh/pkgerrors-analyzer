package wrap

import "github.com/pkg/errors"

func example() {
	var err error

	_ = errors.Wrap(err, "wrapping") // want `use fmt.Errorf with %w instead of pkg/errors.Wrap`

	_ = errors.Wrapf(err, "wrapping %d", 42) // want `use fmt.Errorf with %w instead of pkg/errors.Wrapf`
}
