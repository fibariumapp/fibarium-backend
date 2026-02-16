package auth

import "errors"

var (
	ErrUnauthorized       = errors.New("unauthorized")
	ErrInvalidFingerprint = errors.New("invalid fingerprint")
)
