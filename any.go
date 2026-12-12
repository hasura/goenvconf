package goenvconf

import (
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"strconv"
	"strings"
)

// EnvAny represents either arbitrary value or an environment reference.
type EnvAny struct {
	Value    any     `json:"value,omitempty" jsonschema:"anyof_required=value,description=Default literal value if the env is empty" mapstructure:"value" yaml:"value,omitempty"`
	Variable *string `json:"env,omitempty"   jsonschema:"anyof_required=env,description=Environment variable to be evaluated"        mapstructure:"env"   yaml:"env,omitempty"`
}

// NewEnvAny creates an EnvAny instance.
func NewEnvAny(env string, value any) EnvAny {
	return EnvAny{
		Variable: &env,
		Value:    value,
	}
}

// NewEnvAnyValue creates an EnvAny with a literal value.
func NewEnvAnyValue(value any) EnvAny {
	return EnvAny{
		Value: value,
	}
}

// NewEnvAnyVariable creates an EnvAny with a variable name.
func NewEnvAnyVariable(name string) EnvAny {
	return EnvAny{
		Variable: &name,
	}
}

// IsZero checks if the instance is empty.
func (ev EnvAny) IsZero() bool {
	return (ev.Variable == nil || *ev.Variable == "") &&
		ev.Value == nil
}

// Get gets literal value or from system environment.
func (ev EnvAny) Get() (any, error) {
	if ev.Variable != nil && *ev.Variable != "" {
		rawValue := os.Getenv(*ev.Variable)
		if rawValue != "" {
			result, err := decodeAny(rawValue)
			if err != nil {
				return nil, withVariableName(*ev.Variable, err)
			}

			return result, nil
		}
	}

	return ev.Value, nil
}

// GetCustom gets literal value or from system environment by a custom function.
func (ev EnvAny) GetCustom(getFunc GetEnvFunc) (any, error) {
	if ev.Variable != nil && *ev.Variable != "" {
		rawValue, err := getFunc(*ev.Variable)
		if err != nil && !errors.Is(err, ErrEnvironmentVariableValueRequired) {
			return nil, err
		}

		if rawValue != "" {
			result, err := decodeAny(rawValue)
			if err != nil {
				return nil, withVariableName(*ev.Variable, err)
			}

			return result, nil
		}
	}

	return ev.Value, nil
}

// Equal checks if this instance equals the target value.
func (ev EnvAny) Equal(target EnvAny) bool {
	isSameValue := (ev.Value == nil && target.Value == nil) ||
		(ev.Value != nil && target.Value != nil && reflect.DeepEqual(ev.Value, target.Value))
	if !isSameValue {
		return false
	}

	return equalVariable(ev.Variable, target.Variable)
}

func decodeAny(value string) (any, error) {
	trimmedValue := strings.TrimSpace(value)
	if trimmedValue == "" {
		return value, nil
	}

	if trimmedValue == "null" {
		return nil, nil //nolint:nilnil
	}

	if trimmedValue[0] == '"' || trimmedValue[0] == '{' || trimmedValue[0] == '[' {
		var result any

		err := json.Unmarshal([]byte(trimmedValue), &result)

		return result, err
	}

	if trimmedValue == "true" {
		return true, nil
	}

	if trimmedValue == "false" {
		return false, nil
	}

	// validate if the value is a number.
	isNumber, isFloat := isNumberString(trimmedValue)
	if !isNumber {
		return value, nil
	}

	return decodeAnyNumber(trimmedValue, isFloat)
}

func decodeAnyNumber(value string, isFloat bool) (any, error) {
	if !isFloat {
		intValue, err := strconv.ParseInt(value, 10, bitSize64)
		if err == nil {
			return intValue, nil
		}
	}

	// the integer is out of the int64 range. Decode it as a float, the same way as JSON numbers.
	return parseAnyFloat(value)
}

func parseAnyFloat(value string) (any, error) {
	result, err := strconv.ParseFloat(value, bitSize64)
	if err != nil {
		return nil, err
	}

	return result, nil
}
