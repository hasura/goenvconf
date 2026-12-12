package goenvconf

import (
	"errors"
	"os"
	"strings"
	"time"
)

// EnvDuration represents either a literal duration or an environment reference.
// Values are strings in the format of [time.ParseDuration], e.g. "300ms", "1.5h" or "2h45m".
type EnvDuration struct {
	Value    *string `json:"value,omitempty" jsonschema:"anyof_required=value,description=Default literal value if the env is empty, e.g. 300ms or 1h30m" mapstructure:"value" yaml:"value,omitempty"`
	Variable *string `json:"env,omitempty"   jsonschema:"anyof_required=env,description=Environment variable to be evaluated"                        mapstructure:"env"   yaml:"env,omitempty"`
}

// NewEnvDuration creates an EnvDuration instance.
func NewEnvDuration(env string, value time.Duration) EnvDuration {
	rawValue := value.String()

	return EnvDuration{
		Variable: &env,
		Value:    &rawValue,
	}
}

// NewEnvDurationValue creates an EnvDuration with a literal value.
func NewEnvDurationValue(value time.Duration) EnvDuration {
	rawValue := value.String()

	return EnvDuration{
		Value: &rawValue,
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
// Literal values are equal if they are the same duration, e.g. "1m" and "60s".
func (ev EnvDuration) Equal(target EnvDuration) bool {
	return equalDurationValue(ev.Value, target.Value) &&
		equalVariable(ev.Variable, target.Variable)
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
		return parseDurationValue(*ev.Value)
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
		return parseDurationValue(*ev.Value)
	}

	return 0, getEnvVariableValueRequiredError(ev.Variable)
}

func parseEnvDuration(name string, rawValue string) (time.Duration, error) {
	result, err := time.ParseDuration(rawValue)
	if err != nil {
		// the error of time.ParseDuration contains the value, so it is not wrapped.
		return 0, newParseVariableError(name, "invalid duration value", errInvalidDuration)
	}

	return result, nil
}

func parseDurationValue(rawValue string) (time.Duration, error) {
	result, err := time.ParseDuration(strings.TrimSpace(rawValue))
	if err != nil {
		return 0, newParseEnvFailedErrorWithCause("invalid default duration value", "", err)
	}

	return result, nil
}

func equalDurationValue(left *string, right *string) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}

	if *left == *right {
		return true
	}

	leftDuration, leftErr := time.ParseDuration(strings.TrimSpace(*left))
	rightDuration, rightErr := time.ParseDuration(strings.TrimSpace(*right))

	return leftErr == nil && rightErr == nil && leftDuration == rightDuration
}

var errInvalidDuration = errors.New(
	"expected a duration such as 300ms, 1.5h or 2h45m. Valid units are ns, us, ms, s, m, h",
)
