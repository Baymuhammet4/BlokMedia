package errlst

import "errors"

// list of errors.
var (
	// ErrBadRequest is used when occurs bad request.
	ErrBadRequest = errors.New("bad request")

	// ErrInvalidCredentials is used when occurs invalid credentials.
	ErrInvalidCredentials = errors.New("invalid credentials")

	// ErrInternalServerError is used when occurs internal server error.
	ErrInternalServerError = errors.New("internal server error")

	// ErrConflict is used when occurs conflict in app.
	ErrConflict = errors.New("conflict")

	// ErrNotFound is not found error.
	ErrNotFound = errors.New("not found")

	// ErrUnauthorized error is used when occurs unauthorized error.
	ErrUnauthorized = errors.New("unauthorized")

	// ErrForbidden error is used occurs when we find forbidden error.
	ErrForbidden = errors.New("forbidden error")
)

var (
	// ErrFileSizeExceedLimit is used when user upload more than 10mb.
	ErrFileSizeExceedLimit = errors.New("file size exceeded limit: 10mb")
)

var (
	// ErrInvalidPassword is used when password mismatch.
	ErrInvalidPassword = errors.New("invalid password")
)
