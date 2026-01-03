package helpers

import "errors"

var (
	ErrBodyEmpty     = errors.New("body is empty")
	ErrMalformedJSON = errors.New("malformed JSON")
	ErrInvalidType   = errors.New("invalid type")
)
