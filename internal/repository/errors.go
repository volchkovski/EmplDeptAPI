package repository

import "errors"

var (
	ErrDepNotFound           = errors.New("department not found")
	ErrDepNameExistsInParent = errors.New("department name already exists in parent")
)
