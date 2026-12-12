package goenvconf

import (
	"errors"
	"strconv"
	"strings"
)

const (
	// ErrCodeEmptyEnv is the error code when both value and env fields are null or empty.
	ErrCodeEmptyEnv = "EmptyEnv"
	// ErrCodeEmptyVar is the error code when the value from the environment variable is empty.
	ErrCodeEmptyVar = "EmptyVar"
	// ErrCodeParseEnvFailed is the error code when parsing environment variable failed.
	ErrCodeParseEnvFailed = "ParseEnvFailed"
)

var (
	// ErrEnvironmentValueRequired occurs when both value and env fields are null or empty.
	ErrEnvironmentValueRequired = ParseEnvError{
		Code:   ErrCodeEmptyEnv,
		Detail: "require either value or env",
	}

	// ErrEnvironmentVariableValueRequired the error that occurs when the value from environment variable is empty.
	ErrEnvironmentVariableValueRequired = ParseEnvError{
		Code:   ErrCodeEmptyVar,
		Detail: "the environment variable value is empty",
	}
)

// ParseEnvError structures a detailed error for parsed env.
type ParseEnvError struct {
	Code   string `json:"code"           jsonschema:"enum=EmptyEnv,enum=EmptyVar,enum=ParseEnvFailed"`
	Detail string `json:"detail"`
	Hint   string `json:"hint,omitempty"`

	// cause is the underlying error, e.g. from strconv or encoding/json.
	cause error
}

// NewParseEnvFailedError creates a [ParseEnvError] for parsing env variable errors.
func NewParseEnvFailedError(detail string, hint string) ParseEnvError {
	return ParseEnvError{
		Code:   ErrCodeParseEnvFailed,
		Detail: detail,
		Hint:   hint,
	}
}

// Error returns the error message.
// The message of the underlying error is included without the parsed value,
// so secrets in environment variables are not leaked to logs.
func (pee ParseEnvError) Error() string {
	var builder strings.Builder

	builder.WriteString(pee.Code)
	builder.WriteString(": ")
	builder.WriteString(pee.Detail)

	if pee.cause != nil {
		builder.WriteString(": ")
		builder.WriteString(causeMessage(pee.cause))
	}

	if pee.Hint != "" {
		builder.WriteString(". Hint: ")
		builder.WriteString(pee.Hint)
	}

	return builder.String()
}

// Unwrap returns the underlying error.
func (pee ParseEnvError) Unwrap() error {
	return pee.cause
}

// newParseEnvFailedErrorWithCause creates a [ParseEnvError] for parsing env variable errors with the underlying error.
func newParseEnvFailedErrorWithCause(detail string, hint string, cause error) ParseEnvError {
	result := NewParseEnvFailedError(detail, hint)
	result.cause = cause

	return result
}

// newParseVariableError creates a [ParseEnvError] for a value of the variable that cannot be parsed.
func newParseVariableError(name string, detail string, cause error) ParseEnvError {
	return newParseEnvFailedErrorWithCause(variableErrorPrefix(name)+detail, "", cause)
}

// withVariableName adds the variable name to the error of parsing the variable's value.
func withVariableName(name string, err error) error {
	if err == nil {
		return nil
	}

	var parseErr ParseEnvError
	if errors.As(err, &parseErr) {
		parseErr.Detail = variableErrorPrefix(name) + parseErr.Detail

		return parseErr
	}

	return newParseVariableError(name, "invalid value", err)
}

func variableErrorPrefix(name string) string {
	return "failed to parse " + name + ": "
}

// causeMessage returns the message of the error without the parsed value.
func causeMessage(err error) string {
	var numErr *strconv.NumError
	if errors.As(err, &numErr) {
		return numErr.Err.Error()
	}

	return err.Error()
}
