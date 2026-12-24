package porkbun

import (
	"encoding/json"
	"testing"
)

func TestFlexIntUnmarshal(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    FlexInt
		wantErr bool
	}{
		{name: "number", input: `600`, want: 600},
		{name: "numeric string", input: `"3600"`, want: 3600},
		{name: "negative", input: `"-1"`, want: -1},
		{name: "null", input: `null`, want: 0},
		{name: "empty string", input: `""`, want: 0},
		{name: "invalid string", input: `"fast"`, wantErr: true},
		{name: "invalid number", input: `1.5`, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got FlexInt
			err := json.Unmarshal([]byte(tt.input), &got)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Unmarshal(%s) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("Unmarshal(%s) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}

func TestFlexIntMarshal(t *testing.T) {
	got, err := json.Marshal(FlexInt(600))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "600" {
		t.Errorf("Marshal(600) = %s, want 600", got)
	}
}

func TestFlexBoolUnmarshal(t *testing.T) {
	tests := []struct {
		input string
		want  FlexBool
	}{
		{input: `true`, want: true},
		{input: `"true"`, want: true},
		{input: `1`, want: true},
		{input: `"1"`, want: true},
		{input: `"yes"`, want: true},
		{input: `"YES"`, want: true},
		{input: `"on"`, want: true},
		{input: `false`, want: false},
		{input: `0`, want: false},
		{input: `"no"`, want: false},
		{input: `"off"`, want: false},
		{input: `null`, want: false},
		{input: `"unexpected"`, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			var got FlexBool
			if err := json.Unmarshal([]byte(tt.input), &got); err != nil {
				t.Fatalf("Unmarshal(%s): %v", tt.input, err)
			}
			if got != tt.want {
				t.Errorf("Unmarshal(%s) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestFlexBoolMarshal(t *testing.T) {
	for _, tt := range []struct {
		value FlexBool
		want  string
	}{
		{value: true, want: "true"},
		{value: false, want: "false"},
	} {
		got, err := json.Marshal(tt.value)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != tt.want {
			t.Errorf("Marshal(%v) = %s, want %s", tt.value, got, tt.want)
		}
	}
}
