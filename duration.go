package goenvconf

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"time"
)

// EnvDuration represents either a literal duration or an environment reference.
// Environment values are strings in the format of [time.ParseDuration], e.g. "300ms", "1.5h" or "2h45m".
//
// In JSON, the literal value is a duration string as well. Integers are also accepted as nanoseconds.
// YAML decoders such as gopkg.in/yaml.v3 decode duration strings into [time.Duration] natively.
type EnvDuration struct {
	Value    *time.Duration `json:"value,omitempty" mapstructure:"value" yaml:"value,omitempty"`
	Variable *string        `json:"env,omitempty"   mapstructure:"env"   yaml:"env,omitempty"`
}

// NewEnvDuration creates an EnvDuration instance.
func NewEnvDuration(env string, value time.Duration) EnvDuration {
	return EnvDuration{
		Variable: &env,
		Value:    &value,
	}
}

// NewEnvDurationValue creates an EnvDuration with a literal value.
func NewEnvDurationValue(value time.Duration) EnvDuration {
	return EnvDuration{
		Value: &value,
	}
}

// NewEnvDurationVariable creates an EnvDuration with a variable name.
func NewEnvDurationVariable(name string) EnvDuration {
	return EnvDuration{
		Variable: &name,
	}
}

// IsZero checks if the instance is empty.
func (ev EnvDuration) IsZero() bool {
	return (ev.Variable == nil || *ev.Variable == "") &&
		ev.Value == nil
}

// Equal checks if this instance equals the target value.
func (ev EnvDuration) Equal(target EnvDuration) bool {
	isSameValue := (ev.Value == nil && target.Value == nil) ||
		(ev.Value != nil && target.Value != nil && *ev.Value == *target.Value)
	if !isSameValue {
		return false
	}

	return equalVariable(ev.Variable, target.Variable)
}

// Get gets literal value or from system environment.
func (ev EnvDuration) Get() (time.Duration, error) {
	if ev.IsZero() {
		return 0, ErrEnvironmentValueRequired
	}

	if ev.Variable != nil && *ev.Variable != "" {
		rawValue := strings.TrimSpace(os.Getenv(*ev.Variable))
		if rawValue != "" {
			return parseEnvDuration(*ev.Variable, rawValue)
		}
	}

	if ev.Value != nil {
		return *ev.Value, nil
	}

	return 0, getEnvVariableValueRequiredError(ev.Variable)
}

// GetOrDefault returns the default value if the environment value is empty.
func (ev EnvDuration) GetOrDefault(defaultValue time.Duration) (time.Duration, error) {
	result, err := ev.Get()
	if err != nil {
		if errors.Is(err, ErrEnvironmentVariableValueRequired) {
			return defaultValue, nil
		}

		return 0, err
	}

	return result, nil
}

// GetCustom gets literal value or from system environment by a custom function.
func (ev EnvDuration) GetCustom(getFunc GetEnvFunc) (time.Duration, error) {
	if ev.IsZero() {
		return 0, ErrEnvironmentValueRequired
	}

	if ev.Variable != nil && *ev.Variable != "" {
		rawValue, err := getFunc(*ev.Variable)
		if err != nil && !errors.Is(err, ErrEnvironmentVariableValueRequired) {
			return 0, err
		}

		rawValue = strings.TrimSpace(rawValue)

		if rawValue != "" {
			return parseEnvDuration(*ev.Variable, rawValue)
		}
	}

	if ev.Value != nil {
		return *ev.Value, nil
	}

	return 0, getEnvVariableValueRequiredError(ev.Variable)
}

// envDurationJSON is the JSON encoding of [EnvDuration], with the value as a duration string.
type envDurationJSON struct {
	Value    *string `json:"value,omitempty"`
	Variable *string `json:"env,omitempty"`
}

// MarshalJSON encodes the literal value as a duration string, e.g. "1m30s".
func (ev EnvDuration) MarshalJSON() ([]byte, error) {
	result := envDurationJSON{
		Variable: ev.Variable,
	}

	if ev.Value != nil {
		result.Value = new(ev.Value.String())
	}

	return json.Marshal(result)
}

// UnmarshalJSON decodes the literal value from a duration string, or from an integer of nanoseconds.
func (ev *EnvDuration) UnmarshalJSON(data []byte) error {
	var rawResult struct {
		Value    json.RawMessage `json:"value"`
		Variable *string         `json:"env"`
	}

	err := json.Unmarshal(data, &rawResult)
	if err != nil {
		return err
	}

	value, err := decodeDurationJSON(rawResult.Value)
	if err != nil {
		return err
	}

	ev.Value = value
	ev.Variable = rawResult.Variable

	return nil
}

func decodeDurationJSON(rawValue json.RawMessage) (*time.Duration, error) {
	if len(rawValue) == 0 || bytes.Equal(rawValue, []byte("null")) {
		return nil, nil //nolint:nilnil
	}

	if rawValue[0] != '"' {
		var nanoseconds int64

		err := json.Unmarshal(rawValue, &nanoseconds)
		if err != nil {
			return nil, newParseEnvFailedErrorWithCause(
				"invalid duration value",
				"",
				errInvalidDuration,
			)
		}

		return new(time.Duration(nanoseconds)), nil
	}

	var text string

	err := json.Unmarshal(rawValue, &text)
	if err != nil {
		return nil, err
	}

	result, err := time.ParseDuration(strings.TrimSpace(text))
	if err != nil {
		return nil, newParseEnvFailedErrorWithCause("invalid duration value", "", err)
	}

	return &result, nil
}

func parseEnvDuration(name string, rawValue string) (time.Duration, error) {
	result, err := time.ParseDuration(rawValue)
	if err != nil {
		// the error of time.ParseDuration contains the value, so it is not wrapped.
		return 0, newParseVariableError(name, "invalid duration value", errInvalidDuration)
	}

	return result, nil
}

var errInvalidDuration = errors.New(
	"expected a duration such as 300ms, 1.5h or 2h45m. Valid units are ns, us, ms, s, m, h",
)
