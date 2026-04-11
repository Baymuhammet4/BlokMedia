package httphelper

import (
	"blok/pkg/errlst"
	"blok/pkg/logger"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"go.uber.org/zap"
)

type RestErr interface {
	Status() int
	Code() string
	Error() string
}

// AppError represents a structured application error.
type AppError struct {
	ErrStatus  int    `json:"status"`
	ErrCode    string `json:"code"`
	ErrMessage string `json:"err_message"`
}

// Error implements the error interface.
func (e *AppError) Error() string { return e.ErrMessage }
func (e *AppError) Status() int   { return e.ErrStatus }
func (e *AppError) Code() string  { return e.ErrCode }

// NewRestError creates a new AppError.
func NewRestError(status int, code, message string) *AppError {
	return &AppError{
		ErrStatus:  status,
		ErrCode:    code,
		ErrMessage: message,
	}
}

// Common Error constructors.
// BadRequest error.
func BadRequest(message string) *AppError {
	return NewRestError(http.StatusBadRequest, errlst.ErrBadRequest.Error(), message)
}

// NotFound error.
func NotFound(message string) *AppError {
	return NewRestError(http.StatusNotFound, errlst.ErrNotFound.Error(), message)
}

// InternalServerError error.
func InternalServerError(message string) *AppError {
	return NewRestError(http.StatusInternalServerError, errlst.ErrInternalServerError.Error(), message)
}

// Unauthorized error.
func Unauthorized(message string) *AppError {
	return NewRestError(http.StatusUnauthorized, errlst.ErrUnauthorized.Error(), message)
}

// Forbidden error.
func Forbidden(message string) *AppError {
	return NewRestError(http.StatusForbidden, errlst.ErrForbidden.Error(), message)
}

// Conflict error.
func Conflict(message string) *AppError {
	return NewRestError(http.StatusConflict, errlst.ErrConflict.Error(), message)
}

// ParseError - Automatically maps errors to structured responses.
func ParseError(err error) RestErr {
	switch {
	// Invalid Password.
	case errors.Is(err, errlst.ErrInvalidPassword):
		return Unauthorized(err.Error())
	// Database errors.
	case errors.Is(err, pgx.ErrNoRows):
		return NotFound(err.Error())
	// case errors.Is(err, pgx.ErrTooManyRows):
	// 	return Conflict(err.Error())
	case strings.Contains(err.Error(), "not found"):
		return NotFound(err.Error())
	// SQLSTATE errors.
	case strings.Contains(err.Error(), "SQLSTATE"):
		return ParseSQLError(err)

	// Validation errors.
	case errors.As(err, &validator.ValidationErrors{}):
		return ParseValidationError(err)

	// Custom RestErr handling.
	default:
		var restErr RestErr
		if errors.As(err, &restErr) {
			return restErr
		}

		return InternalServerError("")
	}
}

// ParseSQLError - Maps PostgreSQL errors to HTTP errors.
func ParseSQLError(err error) RestErr {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505": // Unique constraint violation.
			return Conflict(pgErr.Error())
		case "23503": // Foreign key violation.
			return BadRequest(pgErr.Error())
		case "23502": // Not null violation.
			return BadRequest(pgErr.Error())
		case "42601": // Syntax error.
			return BadRequest(pgErr.Error())
		}
	}
	return InternalServerError("")
}

// ParseValidationError - Converts validation errors to structured message.
func ParseValidationError(err error) RestErr {
	var validationErrs validator.ValidationErrors
	if errors.As(err, &validationErrs) {
		errorMsg := "Validation failed for: "
		for _, fieldErr := range validationErrs {
			errorMsg += fmt.Sprintf("%s (%s), ", fieldErr.Field(), fieldErr.Tag())
		}
		return BadRequest(strings.TrimSuffix(errorMsg, ", "))
	}
	return BadRequest("Invalid input data")
}

// WriteJSONError - Standardized error response handler for Fiber.
func WriteJSONError(c *fiber.Ctx, err error) error {
	parsedErr := ParseError(err)

	reqID := c.Get("X-Request-ID")
	if reqID == "" {
		reqID = "unknown"
	}

	// Get logger from context (stored by middleware)
	var zapLogger logger.Logger
	if log := c.Locals("logger"); log != nil {
		zapLogger = log.(logger.Logger)
	} else {
		// Fallback: create new logger if not in context (shouldn't happen in production)
		var logErr error
		zapLogger, logErr = logger.NewZapLogger()
		if logErr != nil {
			return logErr
		}
	}

	zapLogger.Error("HTTP_ERROR_RESPONSE",
		zap.Int("status_code", parsedErr.Status()),
		zap.String("error_code", parsedErr.Code()),
		zap.String("error_message", parsedErr.Error()),
		zap.String("request_id", reqID),
		zap.String("method", c.Method()),
		zap.String("path", c.Path()),
		zap.String("remote_addr", c.IP()),
		zap.Error(err),
	)

	return c.Status(parsedErr.Status()).JSON(fiber.Map{
		"status":      parsedErr.Status(),
		"code":        parsedErr.Code(),
		"err_message": parsedErr.Error(),
	})
}
