package domain

import "errors"

var (
	ErrNotFound       = errors.New("not found")
	ErrAlreadyExists  = errors.New("already exists")
	ErrFKViolation    = errors.New("foreign key violation")
	ErrCheckViolation = errors.New("check violation")

	ErrUnauthorized = errors.New("unauthorized")

	ErrHasChildren = errors.New("person has children")
	ErrIsRoot      = errors.New("person is root")
	ErrCycle       = errors.New("genealogy cycle detected")
	ErrInvalidData = errors.New("invalid data")
)
