package domain

type Code string

const (
	CodeUnauthorized  Code = "unauthorized"
	CodeInvalidInput  Code = "invalid_input"
	CodeNotFound      Code = "not_found"
	CodeConflict      Code = "conflict"
	CodeInternalError Code = "internal_error"
)

type Error struct {
	Code    Code
	Message string
}

func NewError(code Code, message string) *Error {
	return &Error{
		Code:    code,
		Message: message,
	}
}

func (e *Error) Error() string {
	return e.Message
}

var ErrInternalServerError = NewError(CodeInternalError, "internal error")
