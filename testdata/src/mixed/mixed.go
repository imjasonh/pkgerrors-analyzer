package mixed

import (
	"fmt"

	"github.com/pkg/errors"
)

func example() {
	var err error

	_ = errors.New("failed") // want `use errors.New instead of pkg/errors.New`

	_ = errors.Wrap(err, "wrap") // want `use fmt.Errorf with %w instead of pkg/errors.Wrap`

	fmt.Println("keep fmt import")
}
