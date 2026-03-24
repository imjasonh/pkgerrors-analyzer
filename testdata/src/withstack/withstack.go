package withstack

import "github.com/pkg/errors"

func example() {
	var err error
	_ = errors.WithStack(err) // want `pkg/errors.WithStack has no stdlib equivalent; stack trace will be lost if removed`
}
