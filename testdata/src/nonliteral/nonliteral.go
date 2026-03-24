package nonliteral

import "github.com/pkg/errors"

func example() {
	var err error
	msg := "dynamic message"

	_ = errors.Wrap(err, msg) // want `use fmt.Errorf with %w instead of pkg/errors.Wrap`

	fmtStr := "dynamic %d"
	_ = errors.Wrapf(err, fmtStr, 42) // want `use fmt.Errorf with %w instead of pkg/errors.Wrapf`
}
