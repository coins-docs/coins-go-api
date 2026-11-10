package exception

import "fmt"

// CoinsApiException represents an API error
type CoinsApiException struct {
	Code    int
	Message string
	Cause   error
}

// NewCoinsApiException creates a new CoinsApiException with code and message
func NewCoinsApiException(code int, message string) *CoinsApiException {
	return &CoinsApiException{Code: code, Message: message}
}

// NewCoinsApiExceptionMsg creates a new CoinsApiException with message only
func NewCoinsApiExceptionMsg(message string) *CoinsApiException {
	return &CoinsApiException{Code: -1, Message: message}
}

// NewCoinsApiExceptionWithCause creates a new CoinsApiException with cause
func NewCoinsApiExceptionWithCause(code int, message string, cause error) *CoinsApiException {
	return &CoinsApiException{Code: code, Message: message, Cause: cause}
}

// Error implements the error interface
func (e *CoinsApiException) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("CoinsApiException(code=%d): %s, caused by: %v", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("CoinsApiException(code=%d): %s", e.Code, e.Message)
}

// Unwrap returns the underlying cause
func (e *CoinsApiException) Unwrap() error {
	return e.Cause
}
