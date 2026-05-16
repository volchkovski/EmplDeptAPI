package service

import "errors"

var (
	ErrDepNotFound           = errors.New("department not found")
	ErrDepNameExistsInParent = errors.New("department name already exists in parent")
	ErrValidation            = errors.New("validation error")
	ErrCycle                 = errors.New("department cycle detected")
	ErrSelfParent            = errors.New("department cannot be its own parent")
)

type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string { return e.Message }
func (e *ValidationError) Is(target error) bool { return target == ErrValidation }
