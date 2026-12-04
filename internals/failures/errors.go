package failures

import (
	"errors"
)

var (
	UserNotFound        = errors.New("User not found")
	UserAlreadyVerified = errors.New("User already verified")
	UserAlreadyExists   = errors.New("User already exists")
)
