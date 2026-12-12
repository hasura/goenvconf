package goenvconf

import (
	"errors"
	"os"
	"strings"
	"uuid"
)

// EnvUUID represents either a literal UUID or an environment reference.
// Environment values are strings in any format accepted by [uuid.Parse], e.g. "123e4567-e89b-12d3-a456-426614174000".
//
// The literal value is encoded as a UUID string in JSON and YAML.
// To decode it with mapstructure, enable the mapstructure.TextUnmarshallerHookFunc decode hook.
type EnvUUID struct {
	Value    *uuid.UUID `json:"value,omitempty" mapstructure:"value" yaml:"value,omitempty"`
	Variable *string    `json:"env,omitempty"   mapstructure:"env"   yaml:"env,omitempty"`
}

// NewEnvUUID creates an EnvUUID instance.
func NewEnvUUID(env string, value uuid.UUID) EnvUUID {
	return EnvUUID{
		Variable: &env,
		Value:    &value,
	}
}

// NewEnvUUIDValue creates an EnvUUID with a literal value.
func NewEnvUUIDValue(value uuid.UUID) EnvUUID {
	return EnvUUID{
		Value: &value,
	}
}

// NewEnvUUIDVariable creates an EnvUUID with a variable name.
func NewEnvUUIDVariable(name string) EnvUUID {
	return EnvUUID{
		Variable: &name,
	}
}

// IsZero checks if the instance is empty.
func (ev EnvUUID) IsZero() bool {
	return (ev.Variable == nil || *ev.Variable == "") &&
		ev.Value == nil
}

// Equal checks if this instance equals the target value.
func (ev EnvUUID) Equal(target EnvUUID) bool {
	isSameValue := (ev.Value == nil && target.Value == nil) ||
		(ev.Value != nil && target.Value != nil && *ev.Value == *target.Value)
	if !isSameValue {
		return false
	}

	return equalVariable(ev.Variable, target.Variable)
}

// Get gets literal value or from system environment.
func (ev EnvUUID) Get() (uuid.UUID, error) {
	if ev.IsZero() {
		return uuid.Nil(), ErrEnvironmentValueRequired
	}

	if ev.Variable != nil && *ev.Variable != "" {
		rawValue := strings.TrimSpace(os.Getenv(*ev.Variable))
		if rawValue != "" {
			return parseEnvUUID(*ev.Variable, rawValue)
		}
	}

	if ev.Value != nil {
		return *ev.Value, nil
	}

	return uuid.Nil(), getEnvVariableValueRequiredError(ev.Variable)
}

// GetOrDefault returns the default value if the environment value is empty.
func (ev EnvUUID) GetOrDefault(defaultValue uuid.UUID) (uuid.UUID, error) {
	result, err := ev.Get()
	if err != nil {
		if errors.Is(err, ErrEnvironmentVariableValueRequired) {
			return defaultValue, nil
		}

		return uuid.Nil(), err
	}

	return result, nil
}

// GetCustom gets literal value or from system environment by a custom function.
func (ev EnvUUID) GetCustom(getFunc GetEnvFunc) (uuid.UUID, error) {
	if ev.IsZero() {
		return uuid.Nil(), ErrEnvironmentValueRequired
	}

	if ev.Variable != nil && *ev.Variable != "" {
		rawValue, err := getFunc(*ev.Variable)
		if err != nil && !errors.Is(err, ErrEnvironmentVariableValueRequired) {
			return uuid.Nil(), err
		}

		rawValue = strings.TrimSpace(rawValue)

		if rawValue != "" {
			return parseEnvUUID(*ev.Variable, rawValue)
		}
	}

	if ev.Value != nil {
		return *ev.Value, nil
	}

	return uuid.Nil(), getEnvVariableValueRequiredError(ev.Variable)
}

func parseEnvUUID(name string, rawValue string) (uuid.UUID, error) {
	result, err := uuid.Parse(rawValue)
	if err != nil {
		return uuid.Nil(), newParseVariableError(name, "invalid UUID value", err)
	}

	return result, nil
}
