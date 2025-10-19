package errs

import "errors"

var (
	ErrDBNotFound    = errors.New("not found")
	ErrDBNotAffected = errors.New("not affected")
)
