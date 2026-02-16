package validation

import (
	"fmt"
	"strings"
)

// Error is a validation error comprising a number
// of individual parameter errors.
type Error struct {
	ParamErrors []ParamError
}

type ParamError struct {
	Param   string
	Code    string
	Message string
}

// NewError constructs a new Error with a single parameter error.
func NewError(param, code, msg string) Error {
	return Error{ParamErrors: []ParamError{
		{
			Param:   param,
			Code:    code,
			Message: msg,
		},
	}}
}

// Append adds a new parameter error to the validation error.
func (e *Error) Append(param, code, msg string) {
	e.ParamErrors = append(e.ParamErrors, ParamError{
		Param:   param,
		Code:    code,
		Message: msg,
	})
}

// IsNil returns true if there are no parameter errors.
func (e Error) IsNil() bool {
	return len(e.ParamErrors) == 0
}

// Error returns a validation error message.
func (e Error) Error() string {
	if e.IsNil() {
		return ""
	}

	messages := make([]string, 0, len(e.ParamErrors))
	for _, pe := range e.ParamErrors {
		messages = append(messages, fmt.Sprintf("%s: %s", pe.Param, pe.Message))
	}

	return fmt.Sprintf("validate: %s", strings.Join(messages, ","))
}
