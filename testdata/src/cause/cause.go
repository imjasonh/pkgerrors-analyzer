package cause

import (
	"io"

	"github.com/pkg/errors"
)

func example() {
	var err error

	if errors.Cause(err) == io.EOF { // want `use errors.Is instead of pkg/errors.Cause comparison`
		return
	}

	if errors.Cause(err) != io.EOF { // want `use errors.Is instead of pkg/errors.Cause comparison`
		return
	}

	_ = errors.Cause(err) // want `use errors.Is or errors.As instead of pkg/errors.Cause`
}
