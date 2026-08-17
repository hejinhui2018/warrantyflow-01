package domain

import "errors"

var ErrNotFound = errors.New("not found")
var ErrInvalidTransition = errors.New("invalid claim transition")
var ErrInsufficientPart = errors.New("insufficient part inventory")
