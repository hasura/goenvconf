package goenvconf

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"uuid"
)

const testUUID = "123e4567-e89b-12d3-a456-426614174000"

func TestEnvUUID(t *testing.T) {
	expected := uuid.MustParse(testUUID)
	fallback := uuid.MustParse("00000000-0000-0000-0000-000000000001")

	t.Setenv("UUID_VAR", " "+strings.ToUpper(testUUID)+"\n")
	t.Setenv("UUID_EMPTY", "")
	t.Setenv("UUID_INVALID", "not-a-uuid")

	testCases := []struct {
		Name     string
		Input    EnvUUID
		Expected uuid.UUID
		ErrorMsg string
	}{
		{
			Name:     "literal_value",
			Input:    NewEnvUUIDValue(expected),
			Expected: expected,
		},
		{
			Name:     "variable",
			Input:    NewEnvUUIDVariable("UUID_VAR"),
			Expected: expected,
		},
		{
			Name:     "variable_overrides_value",
			Input:    NewEnvUUID("UUID_VAR", fallback),
			Expected: expected,
		},
		{
			Name:     "empty_variable_uses_fallback",
			Input:    NewEnvUUID("UUID_EMPTY", fallback),
			Expected: fallback,
		},
		{
			Name:     "missing_variable_uses_fallback",
			Input:    NewEnvUUID("UUID_MISSING", fallback),
			Expected: fallback,
		},
		{
			Name:     "zero",
			Input:    EnvUUID{},
			ErrorMsg: ErrEnvironmentValueRequired.Error(),
		},
		{
			Name:     "missing_variable_without_fallback",
			Input:    NewEnvUUIDVariable("UUID_MISSING"),
			ErrorMsg: "UUID_MISSING: " + ErrEnvironmentVariableValueRequired.Error(),
		},
		{
			Name:     "invalid_variable",
			Input:    NewEnvUUIDVariable("UUID_INVALID"),
			ErrorMsg: "ParseEnvFailed: failed to parse UUID_INVALID: invalid UUID value: invalid uuid",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.Name, func(t *testing.T) {
			for _, getter := range []func() (uuid.UUID, error){
				tc.Input.Get,
				func() (uuid.UUID, error) { return tc.Input.GetCustom(OSEnvGetter(context.TODO())) },
			} {
				result, err := getter()
				if tc.ErrorMsg != "" {
					assertErrorContains(t, err, tc.ErrorMsg)
					assertDeepEqual(t, result, uuid.Nil())
				} else {
					assertNilError(t, err)
					assertDeepEqual(t, result, tc.Expected)
				}
			}
		})
	}
}

func TestEnvUUID_ErrorDoesNotLeakValue(t *testing.T) {
	t.Setenv("UUID_SECRET", "s3cr3t")

	_, err := NewEnvUUIDVariable("UUID_SECRET").Get()
	assertErrorContains(t, err, "failed to parse UUID_SECRET")

	if strings.Contains(err.Error(), "s3cr3t") {
		t.Errorf("error message leaks the value: %s", err)
	}
}

func TestEnvUUID_GetCustom(t *testing.T) {
	fallback := uuid.MustParse("00000000-0000-0000-0000-000000000001")

	result, err := NewEnvUUID("CUSTOM_VAR", fallback).
		GetCustom(mockGetEnvFunc(map[string]string{"CUSTOM_VAR": testUUID}, false))
	assertNilError(t, err)
	assertDeepEqual(t, result, uuid.MustParse(testUUID))

	result, err = NewEnvUUID("EMPTY_VAR", fallback).
		GetCustom(mockGetEnvFunc(map[string]string{"EMPTY_VAR": ""}, false))
	assertNilError(t, err)
	assertDeepEqual(t, result, fallback)

	_, err = NewEnvUUIDVariable("CUSTOM_VAR").GetCustom(mockGetEnvFunc(nil, true))
	assertErrorContains(t, err, "mock error")
}

func TestEnvUUID_GetOrDefault(t *testing.T) {
	t.Setenv("UUID_INVALID", "abc")

	fallback := uuid.MustParse(testUUID)

	result, err := NewEnvUUIDVariable("UUID_MISSING").GetOrDefault(fallback)
	assertNilError(t, err)
	assertDeepEqual(t, result, fallback)

	result, err = NewEnvUUIDValue(uuid.Max()).GetOrDefault(fallback)
	assertNilError(t, err)
	assertDeepEqual(t, result, uuid.Max())

	_, err = NewEnvUUIDVariable("UUID_INVALID").GetOrDefault(fallback)

	var parseErr ParseEnvError
	if !errors.As(err, &parseErr) || parseErr.Code != ErrCodeParseEnvFailed {
		t.Errorf("expected a ParseEnvFailed error, got: %v", err)
	}
}

func TestEnvUUID_Equal(t *testing.T) {
	empty := ""
	value := uuid.MustParse(testUUID)

	assertDeepEqual(t, NewEnvUUIDValue(value).Equal(NewEnvUUIDValue(uuid.MustParse(strings.ToUpper(testUUID)))), true)
	assertDeepEqual(t, NewEnvUUIDValue(value).Equal(NewEnvUUIDValue(uuid.Max())), false)
	assertDeepEqual(t, NewEnvUUIDValue(value).Equal(EnvUUID{}), false)
	assertDeepEqual(t, EnvUUID{Variable: &empty}.Equal(EnvUUID{}), true)
	assertDeepEqual(t, NewEnvUUIDVariable("A").Equal(NewEnvUUIDVariable("B")), false)
	assertDeepEqual(t, EnvUUID{}.IsZero(), true)
	assertDeepEqual(t, EnvUUID{Variable: &empty}.IsZero(), true)
	assertDeepEqual(t, NewEnvUUIDVariable("A").IsZero(), false)
}

func TestEnvUUID_JSON(t *testing.T) {
	var result EnvUUID

	assertNilError(t, json.Unmarshal([]byte(`{"value":"`+strings.ToUpper(testUUID)+`","env":"ID"}`), &result))

	if !result.Equal(NewEnvUUID("ID", uuid.MustParse(testUUID))) {
		t.Fatalf("unexpected result: %v", result)
	}

	output, err := json.Marshal(result)
	assertNilError(t, err)
	assertDeepEqual(t, string(output), `{"value":"`+testUUID+`","env":"ID"}`)

	err = json.Unmarshal([]byte(`{"value":"abc"}`), &result)
	assertErrorContains(t, err, "invalid uuid")
}
