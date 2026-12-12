package goenvconf

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// ParseStringMapFromString parses a string map from a string with format:
//
//	<key1>=<value1>;<key2>=<value2>
//
// Only the first '=' of each item separates the key from the value, so values may contain '='.
// Empty items, e.g. from a trailing ';', are ignored. Keys and values are kept as is, without trimming spaces.
func ParseStringMapFromString(input string) (map[string]string, error) {
	return parseStringMap(input, false)
}

// parseStringMap parses a map from a string with format <key1>=<value1>;<key2>=<value2>.
// If trim is true, spaces around keys and values are removed.
func parseStringMap(input string, trim bool) (map[string]string, error) {
	result := make(map[string]string)
	if input == "" {
		return result, nil
	}

	index := -1

	for rawItem := range strings.SplitSeq(input, ";") {
		index++

		if rawItem == "" || (trim && strings.TrimSpace(rawItem) == "") {
			continue
		}

		key, value, found := strings.Cut(rawItem, "=")
		if trim {
			key = strings.TrimSpace(key)
			value = strings.TrimSpace(value)
		}

		if !found || key == "" {
			// the hint is the item index. The item may contain a secret value without '='.
			return nil, NewParseEnvFailedError(
				"invalid string map syntax, expected: <key1>=<value1>;<key2>=<value2>",
				strconv.Itoa(index),
			)
		}

		result[key] = value
	}

	return result, nil
}

// ParseIntegerMapFromString parses an integer map from a string with format:
//
//	<key1>=<value1>;<key2>=<value2>
//
// Spaces around keys and values are trimmed.
func ParseIntegerMapFromString[T int | int8 | int16 | int32 | int64 | uint | uint8 | uint16 | uint32 | uint64](
	input string,
) (map[string]T, error) {
	rawValues, err := parseStringMap(input, true)
	if err != nil {
		return nil, err
	}

	result := make(map[string]T)

	for key, value := range rawValues {
		intValue, err := parseInt[T](value)
		if err != nil {
			return nil, newParseEnvFailedErrorWithCause("invalid integer map syntax", key, err)
		}

		result[key] = intValue
	}

	return result, nil
}

// ParseFloatMapFromString parses a float map from a string with format:
//
//	<key1>=<value1>;<key2>=<value2>
//
// Spaces around keys and values are trimmed.
func ParseFloatMapFromString[T float32 | float64](input string) (map[string]T, error) {
	rawValues, err := parseStringMap(input, true)
	if err != nil {
		return nil, err
	}

	result := make(map[string]T)

	for key, value := range rawValues {
		floatValue, err := parseFloat[T](value)
		if err != nil {
			return nil, newParseEnvFailedErrorWithCause("invalid float map syntax", key, err)
		}

		result[key] = floatValue
	}

	return result, nil
}

// ParseBoolMapFromString parses a bool map from a string with format:
//
//	<key1>=<value1>;<key2>=<value2>
//
// Spaces around keys and values are trimmed.
func ParseBoolMapFromString(input string) (map[string]bool, error) {
	rawValues, err := parseStringMap(input, true)
	if err != nil {
		return nil, err
	}

	result := make(map[string]bool)

	for key, value := range rawValues {
		boolValue, err := strconv.ParseBool(value)
		if err != nil {
			return nil, newParseEnvFailedErrorWithCause("invalid boolean map syntax", key, err)
		}

		result[key] = boolValue
	}

	return result, nil
}

// ParseStringSliceFromString parses a string slice from a comma-separated string.
func ParseStringSliceFromString(input string) []string {
	if input == "" {
		return []string{}
	}

	return strings.Split(input, ",")
}

// ParseIntSliceFromString parses an integer slice from a comma-separated string.
func ParseIntSliceFromString[T int | int8 | int16 | int32 | int64 | uint | uint8 | uint16 | uint32 | uint64](
	input string,
) ([]T, error) {
	return parseIntSliceFromStringWithErrorPrefix[T](input, "")
}

func parseIntSliceFromStringWithErrorPrefix[T int | int8 | int16 | int32 | int64 | uint | uint8 | uint16 | uint32 | uint64](
	input string,
	errorPrefix string,
) ([]T, error) {
	rawValues := ParseStringSliceFromString(input)
	results := make([]T, len(rawValues))

	for index, val := range rawValues {
		intVal, err := parseInt[T](val)
		if err != nil {
			return nil, newParseEnvFailedErrorWithCause(
				errorPrefix+"invalid integer slice syntax",
				strconv.Itoa(index),
				err,
			)
		}

		results[index] = intVal
	}

	return results, nil
}

// ParseFloatSliceFromString parses a floating-point number slice from a comma-separated string.
func ParseFloatSliceFromString[T float32 | float64](input string) ([]T, error) {
	return parseFloatSliceFromStringWithErrorPrefix[T](input, "")
}

func parseFloatSliceFromStringWithErrorPrefix[T float32 | float64](
	input string,
	errorPrefix string,
) ([]T, error) {
	rawValues := ParseStringSliceFromString(input)
	results := make([]T, len(rawValues))

	for index, val := range rawValues {
		floatVal, err := parseFloat[T](val)
		if err != nil {
			return nil, newParseEnvFailedErrorWithCause(
				errorPrefix+"invalid floating-point number slice syntax",
				strconv.Itoa(index),
				err,
			)
		}

		results[index] = floatVal
	}

	return results, nil
}

// ParseBoolSliceFromString parses a boolean slice from a comma-separated string.
func ParseBoolSliceFromString(input string) ([]bool, error) {
	return parseBoolSliceFromStringWithErrorPrefix(input, "")
}

func parseBoolSliceFromStringWithErrorPrefix(input string, errorPrefix string) ([]bool, error) {
	rawValues := ParseStringSliceFromString(input)
	results := make([]bool, len(rawValues))

	for index, val := range rawValues {
		boolVal, err := strconv.ParseBool(strings.TrimSpace(val))
		if err != nil {
			return nil, newParseEnvFailedErrorWithCause(
				errorPrefix+"invalid boolean slice syntax",
				strconv.Itoa(index),
				err,
			)
		}

		results[index] = boolVal
	}

	return results, nil
}

// OSEnvGetter wraps the GetOSEnv function with context.
func OSEnvGetter(_ context.Context) GetEnvFunc {
	return GetOSEnv
}

// GetOSEnv implements the GetEnvFunc with OS environment.
func GetOSEnv(s string) (string, error) {
	value, ok := os.LookupEnv(s)
	if !ok {
		return value, ErrEnvironmentVariableValueRequired
	}

	return value, nil
}

// equalVariable checks if two variable names are equal. A nil name equals an empty name.
func equalVariable(left *string, right *string) bool {
	var leftName, rightName string

	if left != nil {
		leftName = *left
	}

	if right != nil {
		rightName = *right
	}

	return leftName == rightName
}

func getEnvVariableValueRequiredError(envName *string) error {
	if envName != nil {
		return fmt.Errorf("%s: %w", *envName, ErrEnvironmentVariableValueRequired)
	}

	return ErrEnvironmentVariableValueRequired
}

const (
	bitSize8  = 8
	bitSize16 = 16
	bitSize32 = 32
	bitSize64 = 64
)

func parseInt[T int | int8 | int16 | int32 | int64 | uint | uint8 | uint16 | uint32 | uint64]( //nolint:cyclop,ireturn
	val string,
) (T, error) {
	var zero T

	trimmed := strings.TrimSpace(val)

	switch any(zero).(type) {
	case int:
		return parseSignedInt[T](trimmed, strconv.IntSize)
	case int8:
		return parseSignedInt[T](trimmed, bitSize8)
	case int16:
		return parseSignedInt[T](trimmed, bitSize16)
	case int32:
		return parseSignedInt[T](trimmed, bitSize32)
	case uint:
		return parseUnsignedInt[T](trimmed, strconv.IntSize)
	case uint8:
		return parseUnsignedInt[T](trimmed, bitSize8)
	case uint16:
		return parseUnsignedInt[T](trimmed, bitSize16)
	case uint32:
		return parseUnsignedInt[T](trimmed, bitSize32)
	case uint64:
		return parseUnsignedInt[T](trimmed, bitSize64)
	default:
		return parseSignedInt[T](trimmed, bitSize64)
	}
}

// parseSignedInt parses a signed integer with the bit size of T, so out-of-range values are rejected instead of wrapping around.
func parseSignedInt[T int | int8 | int16 | int32 | int64 | uint | uint8 | uint16 | uint32 | uint64]( //nolint:ireturn
	val string,
	bitSize int,
) (T, error) {
	result, err := strconv.ParseInt(val, 10, bitSize)
	if err != nil {
		return 0, err
	}

	return T(result), nil
}

// parseUnsignedInt parses an unsigned integer with the bit size of T.
func parseUnsignedInt[T int | int8 | int16 | int32 | int64 | uint | uint8 | uint16 | uint32 | uint64]( //nolint:ireturn
	val string,
	bitSize int,
) (T, error) {
	result, err := strconv.ParseUint(val, 10, bitSize)
	if err != nil {
		return 0, err
	}

	return T(result), nil
}

func parseFloat[T float32 | float64](val string) (T, error) { //nolint:ireturn
	var zero T

	trimmed := strings.TrimSpace(val)

	switch any(zero).(type) {
	case float32:
		result, err := strconv.ParseFloat(trimmed, 32)
		if err != nil {
			return zero, err
		}

		return T(result), nil
	default:
		result, err := strconv.ParseFloat(trimmed, 64)
		if err != nil {
			return zero, err
		}

		return T(result), err
	}
}

// isNumberString checks if the value is a number in JSON syntax, with an optional leading '+'.
// Integers with leading zeros such as "007" are not numbers, so they are kept as strings.
// The second result is true if the number has a fraction or an exponent.
func isNumberString(value string) (bool, bool) { //nolint:cyclop
	index := 0
	if index < len(value) && (value[index] == '+' || value[index] == '-') {
		index++
	}

	// integer part: "0" or a non-zero digit followed by digits.
	switch {
	case index < len(value) && value[index] == '0':
		index++
	case index < len(value) && value[index] >= '1' && value[index] <= '9':
		index = skipDigits(value, index)
	default:
		return false, false
	}

	isFloat := false

	if index < len(value) && value[index] == '.' {
		isFloat = true

		next := skipDigits(value, index+1)
		if next == index+1 {
			return false, false
		}

		index = next
	}

	if index < len(value) && (value[index] == 'e' || value[index] == 'E') {
		isFloat = true
		index++

		if index < len(value) && (value[index] == '+' || value[index] == '-') {
			index++
		}

		next := skipDigits(value, index)
		if next == index {
			return false, false
		}

		index = next
	}

	if index != len(value) {
		return false, false
	}

	return true, isFloat
}

// skipDigits returns the index of the first non-digit character at or after start.
func skipDigits(value string, start int) int {
	index := start
	for index < len(value) && value[index] >= '0' && value[index] <= '9' {
		index++
	}

	return index
}
