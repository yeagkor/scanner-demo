package totp

import "errors"

const (
	PeriodSeconds = 30
	SkewSeconds   = 1
)

var (
	ErrInvalidCode = errors.New("invalid code")
)
