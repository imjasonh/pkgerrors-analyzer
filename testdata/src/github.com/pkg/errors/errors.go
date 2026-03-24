package errors

import "fmt"

func New(text string) error {
	return fmt.Errorf("%s", text)
}

func Errorf(format string, args ...interface{}) error {
	return fmt.Errorf(format, args...)
}

func Wrap(err error, message string) error {
	return fmt.Errorf("%s: %w", message, err)
}

func Wrapf(err error, format string, args ...interface{}) error {
	return fmt.Errorf(format+": %w", append(args, err)...)
}

func WithMessage(err error, message string) error {
	return fmt.Errorf("%s: %w", message, err)
}

func WithMessagef(err error, format string, args ...interface{}) error {
	return fmt.Errorf(format+": %w", append(args, err)...)
}

func WithStack(err error) error {
	return err
}

func Cause(err error) error {
	return err
}

func Unwrap(err error) error {
	return err
}

func Is(err, target error) bool {
	return err == target
}

func As(err error, target interface{}) bool {
	return false
}
