package client

import (
	"encoding/json"
	"testing"
)

func TestBigInt_UnmarshalJSON(t *testing.T) {
	tests := map[string]struct {
		input string
		want  string
	}{
		"quoted decimal":   {`"123456789012345678901234567890"`, "123456789012345678901234567890"},
		"unquoted decimal": {`42`, "42"},
		"empty string":     {`""`, "0"},
		"null":             {`null`, "0"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			var got BigInt
			testGeneralError(t, "BigInt.UnmarshalJSON", json.Unmarshal([]byte(test.input), &got))

			if got.String() != test.want {
				t.Errorf("got %v, want %v", got.String(), test.want)
			}
		})
	}
}

func TestBigInt_UnmarshalJSON_ReturnsErrorForInvalidValue(t *testing.T) {
	var got BigInt
	if err := json.Unmarshal([]byte(`"not a number"`), &got); err == nil {
		t.Error("expected an error for an invalid big integer")
	}
}

func TestBigInt_MarshalJSON(t *testing.T) {
	tests := map[string]struct {
		input BigInt
		want  string
	}{
		"value": {newBigIntFromString("123456789012345678901234567890"), `"123456789012345678901234567890"`},
		"nil":   {BigInt{}, `"0"`},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := json.Marshal(test.input)
			testGeneralError(t, "BigInt.MarshalJSON", err)

			if string(got) != test.want {
				t.Errorf("got %s, want %s", got, test.want)
			}
		})
	}
}

// MarshalJSON must keep its value receiver so map values use the quoted format.
func TestBigInt_MarshalJSON_QuotesMapValues(t *testing.T) {
	got, err := json.Marshal(map[string]BigInt{"fee": newBigInt(5)})
	testGeneralError(t, "json.Marshal", err)

	if want := `{"fee":"5"}`; string(got) != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
