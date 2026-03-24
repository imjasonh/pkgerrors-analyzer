package basic

import "github.com/pkg/errors"

func example() {
	_ = errors.New("something failed") // want `use errors.New instead of pkg/errors.New`

	var err error
	_ = errors.Unwrap(err) // want `use errors.Unwrap instead of pkg/errors.Unwrap`
	_ = errors.Is(err, err) // want `use errors.Is instead of pkg/errors.Is`

	var target *MyError
	_ = errors.As(err, &target) // want `use errors.As instead of pkg/errors.As`
}

type MyError struct{}

func (e *MyError) Error() string { return "" }
