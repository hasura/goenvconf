package goenvconf

import (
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
			ErrorMsg: "ParseEnvFailed: invalid string map syntax, expected: <key1>=<value1>;<key2>=<value2>. Hint: a",
		},
		{
			Input:    "a=c;b=2",
			ErrorMsg: "ParseEnvFailed: invalid integer map syntax. Hint: a",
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
