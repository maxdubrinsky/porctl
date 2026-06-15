package porkbun

import (
	"bytes"
	"encoding/json"
	"strconv"
)

// FlexInt is an integer that tolerates the Porkbun API's habit of returning
// numbers as JSON strings. It decodes from a JSON number, a numeric string, an
// empty string, or null (the latter two as 0) and always encodes as a number.
type FlexInt int

func (f *FlexInt) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if len(b) == 0 || bytes.Equal(b, []byte("null")) {
		*f = 0
		return nil
	}
	if b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		if s == "" {
			*f = 0
			return nil
		}
		n, err := strconv.Atoi(s)
		if err != nil {
			return err
		}
		*f = FlexInt(n)
		return nil
	}
	n, err := strconv.Atoi(string(b))
	if err != nil {
		return err
	}
	*f = FlexInt(n)
	return nil
}

func (f FlexInt) MarshalJSON() ([]byte, error) {
	return strconv.AppendInt(nil, int64(f), 10), nil
}

// Int returns the value as a plain int.
func (f FlexInt) Int() int { return int(f) }

// FlexBool is a boolean that tolerates the API's mix of representations: a JSON
// bool, "1"/"0", "yes"/"no", "on"/"off", or a bare 1/0.
type FlexBool bool

func (f *FlexBool) UnmarshalJSON(b []byte) error {
	switch string(bytes.ToLower(bytes.TrimSpace(b))) {
	case "true", "1", `"1"`, `"yes"`, `"on"`, `"true"`:
		*f = true
	default:
		*f = false
	}
	return nil
}

func (f FlexBool) MarshalJSON() ([]byte, error) {
	if f {
		return []byte("true"), nil
	}
	return []byte("false"), nil
}

// Bool returns the value as a plain bool.
func (f FlexBool) Bool() bool { return bool(f) }
