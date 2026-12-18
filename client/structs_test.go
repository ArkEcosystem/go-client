// This file is part of Ark Go Client.
//
// (c) Ark Ecosystem <info@ark.io>
//
// For the full copyright and license information, please view the LICENSE
// file that was distributed with this source code.

package client

import (
	"encoding/json"
	"testing"
)

func TestFromTo_MarshalsBothFields(t *testing.T) {
	got, err := json.Marshal(FromTo{From: 1, To: 2})
	testGeneralError(t, "json.Marshal", err)

	if want := `{"from":1,"to":2}`; string(got) != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestFromTo_UnmarshalsBothFields(t *testing.T) {
	var got FromTo
	testGeneralError(t, "json.Unmarshal", json.Unmarshal([]byte(`{"from":1,"to":2}`), &got))

	testResponseStruct(t, "FromTo", got, FromTo{From: float64(1), To: float64(2)})
}
