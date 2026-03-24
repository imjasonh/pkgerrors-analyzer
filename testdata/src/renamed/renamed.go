package renamed

import pkgerrors "github.com/pkg/errors"

func example() {
	var err error

	_ = pkgerrors.New("failed") // want `use errors.New instead of pkg/errors.New`

	_ = pkgerrors.Wrap(err, "wrapping") // want `use fmt.Errorf with %w instead of pkg/errors.Wrap`
}
