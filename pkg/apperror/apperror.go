package apperror

import (
	"errors"
	"fmt"
)

type AppError struct {
	Status  int
	Code    int
	Message string
	Cause   error
}

func (e *AppError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Cause)
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Cause
}

func BadRequest(message string) *AppError {
	return &AppError{Status: 400, Code: 40000, Message: message}
}

func NotFound(message string) *AppError {
	return &AppError{Status: 404, Code: 40400, Message: message}
}

func Conflict(message string) *AppError {
	return &AppError{Status: 409, Code: 40900, Message: message}
}

func Internal(message string, cause error) *AppError {
	return &AppError{Status: 500, Code: 50000, Message: message, Cause: cause}
}

func As(err error) *AppError {
	if err == nil {
		return nil
	}
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr
	}
	return nil
}
