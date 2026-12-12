package goenvconf

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestEnvDuration(t *testing.T) {
	t.Setenv("DURATION_VAR", " 1m30s ")
	t.Setenv("DURATION_EMPTY", "")
	t.Setenv("DURATION_INVALID", "10 apples")

	testCases := []struct {
		Name     string
		Input    EnvDuration
		Expected time.Duration
		ErrorMsg string
	}{
		{
			Name:     "literal_value",
			Input:    NewEnvDurationValue(5 * time.Second),
			Expected: 5 * time.Second,
		},
		{
			Name:     "variable",
			Input:    NewEnvDurationVariable("DURATION_VAR"),
			Expected: 90 * time.Second,
		},
		{
			Name:     "variable_overrides_value",
			Input:    NewEnvDuration("DURATION_VAR", time.Second),
			Expected: 90 * time.Second,
		},
		{
			Name:     "empty_variable_uses_fallback",
			Input:    NewEnvDuration("DURATION_EMPTY", time.Hour),
			Expected: time.Hour,
		},
		{
			Name:     "missing_variable_uses_fallback",
			Input:    NewEnvDuration("DURATION_MISSING", time.Minute),
			Expected: time.Minute,
		},
		{
			Name:     "zero",
			Input:    EnvDuration{},
			ErrorMsg: ErrEnvironmentValueRequired.Error(),
		},
		{
			Name:     "missing_variable_without_fallback",
			Input:    NewEnvDurationVariable("DURATION_MISSING"),
			ErrorMsg: "DURATION_MISSING: " + ErrEnvironmentVariableValueRequired.Error(),
		},
		{
			Name:     "invalid_variable",
			Input:    NewEnvDurationVariable("DURATION_INVALID"),
			ErrorMsg: "ParseEnvFailed: failed to parse DURATION_INVALID: invalid duration value",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.Name, func(t *testing.T) {
			for _, getter := range []func() (time.Duration, error){
				tc.Input.Get,
				func() (time.Duration, error) { return tc.Input.GetCustom(OSEnvGetter(context.TODO())) },
			} {
				result, err := getter()
				if tc.ErrorMsg != "" {
					assertErrorContains(t, err, tc.ErrorMsg)
				} else {
					assertNilError(t, err)
					assertDeepEqual(t, result, tc.Expected)
				}
			}
		})
	}
}

func TestEnvDuration_ErrorDoesNotLeakValue(t *testing.T) {
	t.Setenv("DURATION_SECRET", "s3cr3t")

	_, err := NewEnvDurationVariable("DURATION_SECRET").Get()
	assertErrorContains(t, err, "failed to parse DURATION_SECRET")

	if strings.Contains(err.Error(), "s3cr3t") {
		t.Errorf("error message leaks the value: %s", err)
	}
}

func TestEnvDuration_GetCustom(t *testing.T) {
	result, err := NewEnvDuration("CUSTOM_VAR", time.Second).
		GetCustom(mockGetEnvFunc(map[string]string{"CUSTOM_VAR": "250ms"}, false))
	assertNilError(t, err)
	assertDeepEqual(t, result, 250*time.Millisecond)

	result, err = NewEnvDuration("EMPTY_VAR", time.Second).
		GetCustom(mockGetEnvFunc(map[string]string{"EMPTY_VAR": ""}, false))
	assertNilError(t, err)
	assertDeepEqual(t, result, time.Second)

	_, err = NewEnvDurationVariable("CUSTOM_VAR").GetCustom(mockGetEnvFunc(nil, true))
	assertErrorContains(t, err, "mock error")
}

func TestEnvDuration_GetOrDefault(t *testing.T) {
	t.Setenv("DURATION_INVALID", "abc")

	result, err := NewEnvDurationVariable("DURATION_MISSING").GetOrDefault(time.Minute)
	assertNilError(t, err)
	assertDeepEqual(t, result, time.Minute)

	result, err = NewEnvDurationValue(time.Hour).GetOrDefault(time.Minute)
	assertNilError(t, err)
	assertDeepEqual(t, result, time.Hour)

	_, err = NewEnvDurationVariable("DURATION_INVALID").GetOrDefault(time.Minute)

	var parseErr ParseEnvError
	if !errors.As(err, &parseErr) || parseErr.Code != ErrCodeParseEnvFailed {
		t.Errorf("expected a ParseEnvFailed error, got: %v", err)
	}
}

func TestEnvDuration_Equal(t *testing.T) {
	empty := ""

	assertDeepEqual(t, NewEnvDurationValue(time.Minute).Equal(NewEnvDurationValue(60*time.Second)), true)
	assertDeepEqual(t, NewEnvDurationValue(time.Minute).Equal(NewEnvDurationValue(time.Hour)), false)
	assertDeepEqual(t, NewEnvDurationValue(time.Minute).Equal(EnvDuration{}), false)
	assertDeepEqual(t, EnvDuration{Variable: &empty}.Equal(EnvDuration{}), true)
	assertDeepEqual(t, NewEnvDurationVariable("A").Equal(NewEnvDurationVariable("B")), false)
	assertDeepEqual(t, EnvDuration{}.IsZero(), true)
	assertDeepEqual(t, EnvDuration{Variable: &empty}.IsZero(), true)
	assertDeepEqual(t, NewEnvDurationVariable("A").IsZero(), false)
}

func TestEnvDuration_JSON(t *testing.T) {
	testCases := []struct {
		Name     string
		Input    string
		Expected EnvDuration
		Output   string
		ErrorMsg string
	}{
		{
			Name:     "string",
			Input:    `{"value":"1m30s","env":"TIMEOUT"}`,
			Expected: NewEnvDuration("TIMEOUT", 90*time.Second),
			Output:   `{"value":"1m30s","env":"TIMEOUT"}`,
		},
		{
			Name:     "nanoseconds",
			Input:    `{"value":1500000000}`,
			Expected: NewEnvDurationValue(1500 * time.Millisecond),
			Output:   `{"value":"1.5s"}`,
		},
		{
			Name:     "env_only",
			Input:    `{"env":"TIMEOUT"}`,
			Expected: NewEnvDurationVariable("TIMEOUT"),
			Output:   `{"env":"TIMEOUT"}`,
		},
		{
			Name:     "null_value",
			Input:    `{"value":null}`,
			Expected: EnvDuration{},
			Output:   `{}`,
		},
		{
			Name:     "invalid_string",
			Input:    `{"value":"10 apples"}`,
			ErrorMsg: "ParseEnvFailed: invalid duration value",
		},
		{
			Name:     "invalid_type",
			Input:    `{"value":true}`,
			ErrorMsg: "ParseEnvFailed: invalid duration value: expected a duration",
		},
		{
			Name:     "invalid_float",
			Input:    `{"value":1.5}`,
			ErrorMsg: "ParseEnvFailed: invalid duration value: expected a duration",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.Name, func(t *testing.T) {
			var result EnvDuration

			err := json.Unmarshal([]byte(tc.Input), &result)
			if tc.ErrorMsg != "" {
				assertErrorContains(t, err, tc.ErrorMsg)

				return
			}

			assertNilError(t, err)

			if !result.Equal(tc.Expected) {
				t.Fatalf("expected %v, got %v", tc.Expected, result)
			}

			output, err := json.Marshal(result)
			assertNilError(t, err)
			assertDeepEqual(t, string(output), tc.Output)

			// pointers and nested structs use the same methods.
			type config struct {
				Timeout *EnvDuration `json:"timeout"`
			}

			var nested config

			assertNilError(t, json.Unmarshal([]byte(`{"timeout":`+tc.Input+`}`), &nested))

			if !nested.Timeout.Equal(tc.Expected) {
				t.Fatalf("expected %v, got %v", tc.Expected, nested.Timeout)
			}
		})
	}
}
