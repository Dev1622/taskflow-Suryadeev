package service

import "errors"

type ValidationError struct {
	Fields map[string]string
}

func (e ValidationError) Error() string {
	return "validation failed"
}

type ForbiddenError struct{}

func (ForbiddenError) Error() string {
	return "forbidden"
}

type UnauthorizedError struct{}

func (UnauthorizedError) Error() string {
	return "unauthorized"
}

type NotFoundError struct{}

func (NotFoundError) Error() string {
	return "not found"
}

func AsValidationError(err error) (ValidationError, bool) {
	var target ValidationError
	ok := errors.As(err, &target)
	return target, ok
}

func IsForbidden(err error) bool {
	var target ForbiddenError
	return errors.As(err, &target)
}

func IsUnauthorized(err error) bool {
	var target UnauthorizedError
	return errors.As(err, &target)
}

func IsNotFound(err error) bool {
	var target NotFoundError
	return errors.As(err, &target)
}
