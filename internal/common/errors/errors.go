package errors

import "errors"

var (
	
	ErrNotFound = errors.New("resource not found")

	
	errValidation = errors.New("validation failed")
)


type ValidationError struct {
	Fields map[string]string
}


func (e ValidationError) Error() string {
	return errValidation.Error()
}


func (e ValidationError) Unwrap() error {
	return errValidation
}


func NewValidationError(fields map[string]string) error {
	copyMap := make(map[string]string, len(fields))
	for k, v := range fields {
		copyMap[k] = v
	}
	return ValidationError{Fields: copyMap}
}


func IsValidation(err error) bool {
	return errors.Is(err, errValidation)
}


func ValidationDetails(err error) (map[string]string, bool) {
	var vErr ValidationError
	if errors.As(err, &vErr) {
		return vErr.Fields, true
	}
	return nil, false
}


type ConflictError struct {
	Message string
}


func (e ConflictError) Error() string {
	if e.Message == "" {
		return "conflict"
	}
	return e.Message
}


func (e ConflictError) Unwrap() error {
	return ErrConflict
}


var ErrConflict = errors.New("conflict")


func NewConflictError(message string) error {
	return ConflictError{Message: message}
}
