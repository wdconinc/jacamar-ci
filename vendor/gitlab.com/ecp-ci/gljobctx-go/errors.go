package gljobctx

import "fmt"

// JWKSError indicates an error associate with retrieving/identifying
// the content of the JSON Web Key Store.
type JWKSError struct {
	err error
}

func (j *JWKSError) Error() string {
	return j.err.Error()
}

func newJWKSError(err error) error {
	return &JWKSError{
		err: fmt.Errorf("unable to retrieve key from JWKS endpoint: %w", err),
	}
}
