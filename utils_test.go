package goenvconf

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"testing"
)

func TestParseIntMapFromString(t *testing.T) {
	testCases := []struct {
		Input    string
		Expected map[string]int
		ErrorMsg string
	}{
		{
			Expected: map[string]int{},
		},
		{
			Input: "a=1;b=2;c=3",
			Expected: map[string]int{
				"a": 1,
				"b": 2,
				"c": 3,
			},
		},
		{
			Input:    "a;b=2",
			ErrorMsg: "ParseEnvFailed: invalid string map syntax, expected: <key1>=<value1>;<key2>=<value2>. Hint: 0",
		},
		{
			Input:    "a=c;b=2",
			ErrorMsg: "ParseEnvFailed: invalid integer map syntax: invalid syntax. Hint: a",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.Input, func(t *testing.T) {
			result, err := ParseIntegerMapFromString[int](tc.Input)
			if tc.ErrorMsg != "" {
				assertErrorContains(t, err, tc.ErrorMsg)
			} else {
				assertNilError(t, err)
				assertDeepEqual(t, result, tc.Expected)
			}
		})
	}
}

func TestParseStringMapFromString(t *testing.T) {
	testCases := []struct {
		Name     string
		Input    string
		Expected map[string]string
		ErrorMsg string
	}{
		{
			Name:     "value_with_equals",
			Input:    "url=http://example.com?a=b;token=abc==",
			Expected: map[string]string{"url": "http://example.com?a=b", "token": "abc=="},
		},
		{
			Name:     "trailing_semicolon",
			Input:    "a=1;",
			Expected: map[string]string{"a": "1"},
		},
		{
			Name:     "empty_value",
			Input:    "a=",
			Expected: map[string]string{"a": ""},
		},
		{
			Name:     "spaces_are_kept",
			Input:    "a = 1; b=2",
			Expected: map[string]string{"a ": " 1", " b": "2"},
		},
		{
			Name:     "missing_equals",
			Input:    "a=1;b",
			ErrorMsg: "invalid string map syntax",
		},
		{
			Name:     "empty_key",
			Input:    "=1",
			ErrorMsg: "invalid string map syntax",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.Name, func(t *testing.T) {
			result, err := ParseStringMapFromString(tc.Input)
			if tc.ErrorMsg != "" {
				assertErrorContains(t, err, tc.ErrorMsg)
			} else {
				assertNilError(t, err)
				assertDeepEqual(t, result, tc.Expected)
			}
		})
	}
}

func TestParseTypedMapFromStringTrimSpaces(t *testing.T) {
	intMap, err := ParseIntegerMapFromString[int64](" a = 1 ; b=2; ")
	assertNilError(t, err)
	assertDeepEqual(t, intMap, map[string]int64{"a": 1, "b": 2})

	floatMap, err := ParseFloatMapFromString[float64](" a = 1.5 ;b=2")
	assertNilError(t, err)
	assertDeepEqual(t, floatMap, map[string]float64{"a": 1.5, "b": 2})

	boolMap, err := ParseBoolMapFromString(" a = true ; b=false")
	assertNilError(t, err)
	assertDeepEqual(t, boolMap, map[string]bool{"a": true, "b": false})

	_, err = ParseIntegerMapFromString[int64](" = 1")
	assertErrorContains(t, err, "invalid string map syntax")
}

func TestParseIntOutOfRange(t *testing.T) {
	_, err := ParseIntSliceFromString[int8]("300")
	assertErrorContains(t, err, "invalid integer slice syntax")

	_, err = ParseIntSliceFromString[int16]("40000")
	assertErrorContains(t, err, "invalid integer slice syntax")

	_, err = ParseIntSliceFromString[int32]("3000000000")
	assertErrorContains(t, err, "invalid integer slice syntax")

	_, err = ParseIntegerMapFromString[int8]("a=-129")
	assertErrorContains(t, err, "invalid integer map syntax")

	int8s, err := ParseIntSliceFromString[int8]("-128,127")
	assertNilError(t, err)
	assertDeepEqual(t, int8s, []int8{-128, 127})

	int32s, err := ParseIntSliceFromString[int32]("-2147483648,2147483647")
	assertNilError(t, err)
	assertDeepEqual(t, int32s, []int32{-2147483648, 2147483647})
}

func TestIsNumberString(t *testing.T) {
	testCases := []struct {
		Input    string
		IsNumber bool
		IsFloat  bool
	}{
		{"0", true, false},
		{"123", true, false},
		{"-123", true, false},
		{"+123", true, false},
		{"1.5", true, true},
		{"-0.5", true, true},
		{"1e5", true, true},
		{"1.5E-3", true, true},
		{"007", false, false},
		{"00.5", false, false},
		{"1.", false, false},
		{".5", false, false},
		{"1e", false, false},
		{"1.2.3", false, false},
		{"-", false, false},
		{"+", false, false},
		{"12abc", false, false},
	}

	for _, tc := range testCases {
		t.Run(tc.Input, func(t *testing.T) {
			isNumber, isFloat := isNumberString(tc.Input)
			assertDeepEqual(t, isNumber, tc.IsNumber)
			assertDeepEqual(t, isFloat, tc.IsFloat)
		})
	}
}

func TestDecodeAnyNumbers(t *testing.T) {
	testCases := []struct {
		Input    string
		Expected any
		ErrorMsg string
	}{
		{Input: "007", Expected: "007"},
		{Input: "1e5", Expected: float64(100000)},
		{Input: "42", Expected: int64(42)},
		{Input: "99999999999999999999", Expected: float64(1e20)},
		{Input: "1e999", ErrorMsg: "value out of range"},
	}

	for _, tc := range testCases {
		t.Run(tc.Input, func(t *testing.T) {
			result, err := decodeAny(tc.Input)
			if tc.ErrorMsg != "" {
				assertErrorContains(t, err, tc.ErrorMsg)
				assertDeepEqual(t, result, nil)
			} else {
				assertNilError(t, err)
				assertDeepEqual(t, result, tc.Expected)
			}
		})
	}
}

func TestScalarEnvTrimSpaces(t *testing.T) {
	t.Setenv("TRIM_INT", " 42 ")
	t.Setenv("TRIM_BOOL", " true\n")
	t.Setenv("TRIM_FLOAT", "\t1.5 ")
	t.Setenv("TRIM_BLANK", "  ")

	intValue, err := NewEnvIntVariable("TRIM_INT").Get()
	assertNilError(t, err)
	assertDeepEqual(t, intValue, int64(42))

	boolValue, err := NewEnvBoolVariable("TRIM_BOOL").Get()
	assertNilError(t, err)
	assertDeepEqual(t, boolValue, true)

	floatValue, err := NewEnvFloatVariable("TRIM_FLOAT").Get()
	assertNilError(t, err)
	assertDeepEqual(t, floatValue, 1.5)

	intValue, err = NewEnvInt("TRIM_BLANK", 7).Get()
	assertNilError(t, err)
	assertDeepEqual(t, intValue, int64(7))

	intValue, err = NewEnvIntVariable("TRIM_INT").GetCustom(GetOSEnv)
	assertNilError(t, err)
	assertDeepEqual(t, intValue, int64(42))

	boolValue, err = NewEnvBoolVariable("TRIM_BOOL").GetCustom(GetOSEnv)
	assertNilError(t, err)
	assertDeepEqual(t, boolValue, true)

	floatValue, err = NewEnvFloatVariable("TRIM_FLOAT").GetCustom(GetOSEnv)
	assertNilError(t, err)
	assertDeepEqual(t, floatValue, 1.5)

	// strings are not trimmed.
	t.Setenv("TRIM_STRING", " foo ")

	stringValue, err := NewEnvStringVariable("TRIM_STRING").Get()
	assertNilError(t, err)
	assertDeepEqual(t, stringValue, " foo ")
}

func TestEnvStringEmptyVariable(t *testing.T) {
	t.Setenv("STRING_EMPTY", "")

	input := NewEnvString("STRING_EMPTY", "fallback")

	result, err := input.Get()
	assertNilError(t, err)
	assertDeepEqual(t, result, "")

	result, err = input.GetCustom(GetOSEnv)
	assertNilError(t, err)
	assertDeepEqual(t, result, "")

	result, err = NewEnvString("STRING_MISSING_VAR", "fallback").Get()
	assertNilError(t, err)
	assertDeepEqual(t, result, "fallback")

	_, err = NewEnvStringVariable("STRING_MISSING_VAR").Get()
	assertErrorContains(t, err, ErrEnvironmentVariableValueRequired.Error())
}

func TestEqualEmptyVariable(t *testing.T) {
	empty := ""

	assertDeepEqual(t, EnvString{Variable: &empty}.Equal(EnvString{}), true)
	assertDeepEqual(t, EnvInt{Variable: &empty}.Equal(EnvInt{}), true)
	assertDeepEqual(t, EnvStringSlice{Variable: &empty}.Equal(EnvStringSlice{}), true)
	assertDeepEqual(t, EnvMapString{Variable: &empty}.Equal(EnvMapString{}), true)
	assertDeepEqual(t, EnvAny{Variable: &empty}.Equal(EnvAny{}), true)
	assertDeepEqual(t, EnvJSON{Variable: &empty}.Equal(EnvJSON{}), true)
	assertDeepEqual(t, NewEnvStringVariable("FOO").Equal(EnvString{}), false)
	assertDeepEqual(t, NewEnvMapFloatValue(nil).Equal(NewEnvMapFloatValue(map[string]float64{})), true)
	assertDeepEqual(t, NewEnvMapBoolValue(nil).Equal(NewEnvMapBoolValue(map[string]bool{})), true)
}

func TestParseErrorsNameVariableWithoutValue(t *testing.T) {
	const secret = "s3cr3t-value"

	t.Setenv("BAD_INT", secret)
	t.Setenv("BAD_BOOL", secret)
	t.Setenv("BAD_FLOAT", secret)
	t.Setenv("BAD_INT_MAP", "a="+secret)
	t.Setenv("BAD_MAP", secret)
	t.Setenv("BAD_JSON", "{"+secret)

	getErrors := []func() error{
		func() error { _, err := NewEnvIntVariable("BAD_INT").Get(); return err },
		func() error { _, err := NewEnvIntVariable("BAD_INT").GetCustom(GetOSEnv); return err },
		func() error { _, err := NewEnvBoolVariable("BAD_BOOL").Get(); return err },
		func() error { _, err := NewEnvBoolVariable("BAD_BOOL").GetCustom(GetOSEnv); return err },
		func() error { _, err := NewEnvFloatVariable("BAD_FLOAT").Get(); return err },
		func() error { _, err := NewEnvFloatVariable("BAD_FLOAT").GetCustom(GetOSEnv); return err },
		func() error { _, err := NewEnvIntSliceVariable("BAD_INT").Get(); return err },
		func() error { _, err := NewEnvMapIntVariable("BAD_INT_MAP").Get(); return err },
		func() error { _, err := NewEnvMapIntVariable("BAD_INT_MAP").GetCustom(GetOSEnv); return err },
		func() error { _, err := NewEnvMapStringVariable("BAD_MAP").Get(); return err },
		func() error { _, err := NewEnvJSONVariable("BAD_JSON").Get(); return err },
		func() error { _, err := NewEnvJSONVariable("BAD_JSON").GetCustom(GetOSEnv); return err },
	}

	for i, getError := range getErrors {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			err := getError()
			assertErrorContains(t, err, "ParseEnvFailed: failed to parse BAD_")

			if strings.Contains(err.Error(), secret) {
				t.Errorf("error message leaks the value: %s", err)
			}

			var parseErr ParseEnvError
			if !errors.As(err, &parseErr) || parseErr.Code != ErrCodeParseEnvFailed {
				t.Errorf("expected a ParseEnvFailed error, got: %#v", err)
			}

			if errors.Is(err, ErrEnvironmentValueRequired) || errors.Is(err, ErrEnvironmentVariableValueRequired) {
				t.Errorf("unexpected sentinel error match: %s", err)
			}
		})
	}
}

func TestParseErrorUnwrap(t *testing.T) {
	t.Setenv("BAD_INT", "abc")
	t.Setenv("BIG_INT", "99999999999999999999")
	t.Setenv("BAD_JSON", "{")

	_, err := NewEnvIntVariable("BAD_INT").Get()
	assertDeepEqual(t, err.Error(), "ParseEnvFailed: failed to parse BAD_INT: invalid integer value: invalid syntax")

	if !errors.Is(err, strconv.ErrSyntax) {
		t.Errorf("expected strconv.ErrSyntax, got: %s", err)
	}

	_, err = NewEnvIntVariable("BIG_INT").Get()
	if !errors.Is(err, strconv.ErrRange) {
		t.Errorf("expected strconv.ErrRange, got: %s", err)
	}

	var numErr *strconv.NumError
	if !errors.As(err, &numErr) || numErr.Num != "99999999999999999999" {
		t.Errorf("expected the underlying *strconv.NumError, got: %#v", err)
	}

	_, err = NewEnvJSONVariable("BAD_JSON").Get()

	var syntaxErr *json.SyntaxError
	if !errors.As(err, &syntaxErr) {
		t.Errorf("expected the underlying *json.SyntaxError, got: %#v", err)
	}

	_, err = NewEnvIntSliceVariable("BAD_INT").Get()
	if !errors.Is(err, strconv.ErrSyntax) {
		t.Errorf("expected strconv.ErrSyntax, got: %s", err)
	}

	assertDeepEqual(t, ErrEnvironmentValueRequired.Code, ErrCodeEmptyEnv)
	assertDeepEqual(t, ErrEnvironmentVariableValueRequired.Code, ErrCodeEmptyVar)
}
