// Copyright 2021 Google Inc.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package uuid

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestNullUUIDScan(t *testing.T) {
	var u UUID
	var nu NullUUID

	uNilErr := u.Scan(nil)
	nuNilErr := nu.Scan(nil)
	if uNilErr != nil &&
		nuNilErr != nil &&
		uNilErr.Error() != nuNilErr.Error() {
		t.Errorf("expected errors to be equal, got %s, %s", uNilErr, nuNilErr)
	}

	uInvalidStringErr := u.Scan("test")
	nuInvalidStringErr := nu.Scan("test")
	if uInvalidStringErr != nil &&
		nuInvalidStringErr != nil &&
		uInvalidStringErr.Error() != nuInvalidStringErr.Error() {
		t.Errorf("expected errors to be equal, got %s, %s", uInvalidStringErr, nuInvalidStringErr)
	}

	valid := "12345678-abcd-1234-abcd-0123456789ab"
	uValidErr := u.Scan(valid)
	nuValidErr := nu.Scan(valid)
	if uValidErr != nuValidErr {
		t.Errorf("expected errors to be equal, got %s, %s", uValidErr, nuValidErr)
	}
}

func TestNullUUIDValue(t *testing.T) {
	var u UUID
	var nu NullUUID

	nuValue, nuErr := nu.Value()
	if nuErr != nil {
		t.Errorf("expected nil err, got err %s", nuErr)
	}
	if nuValue != nil {
		t.Errorf("expected nil value, got non-nil %s", nuValue)
	}

	u = MustParse("12345678-abcd-1234-abcd-0123456789ab")
	nu = NullUUID{
		UUID:  MustParse("12345678-abcd-1234-abcd-0123456789ab"),
		Valid: true,
	}

	uValue, uErr := u.Value()
	nuValue, nuErr = nu.Value()
	if uErr != nil {
		t.Errorf("expected nil err, got err %s", uErr)
	}
	if nuErr != nil {
		t.Errorf("expected nil err, got err %s", nuErr)
	}
	if uValue != nuValue {
		t.Errorf("expected uuid %s and nulluuid %s to be equal ", uValue, nuValue)
	}
}

func TestNullUUIDMarshalText(t *testing.T) {
	tests := []struct {
		nullUUID NullUUID
	}{
		{
			nullUUID: NullUUID{},
		},
		{
			nullUUID: NullUUID{
				UUID:  MustParse("12345678-abcd-1234-abcd-0123456789ab"),
				Valid: true,
			},
		},
	}
	for _, test := range tests {
		var uText []byte
		var uErr error
		nuText, nuErr := test.nullUUID.MarshalText()
		if test.nullUUID.Valid {
			uText, uErr = test.nullUUID.UUID.MarshalText()
		} else {
			uText = []byte("null")
		}
		if nuErr != uErr {
			t.Errorf("expected error %e, got %e", nuErr, uErr)
		}
		if !bytes.Equal(nuText, uText) {
			t.Errorf("expected text data %s, got %s", string(nuText), string(uText))
		}
	}
}

func TestNullUUIDMarshalNullIndependentBuffers(t *testing.T) {
	for _, tc := range []struct {
		name    string
		marshal func(NullUUID) ([]byte, error)
	}{
		{"text", NullUUID.MarshalText},
		{"json", NullUUID.MarshalJSON},
	} {
		t.Run(tc.name, func(t *testing.T) {
			nu := NullUUID{}
			data, err := tc.marshal(nu)
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != "null" {
				t.Fatalf("marshal got %q, want null", data)
			}
			data[0] = 'X'
			t.Cleanup(func() { data[0] = 'n' })
			again, err := tc.marshal(nu)
			if err != nil {
				t.Fatal(err)
			}
			if string(again) != "null" {
				t.Errorf("marshal after editing previous result got %q, want null", again)
			}

			got := NullUUID{UUID: MustParse("12345678-abcd-1234-abcd-0123456789ab"), Valid: true}
			if err := got.UnmarshalText([]byte("null")); err != nil || got != nu {
				t.Errorf("UnmarshalText(null) got (%+v, %v), want (%+v, nil)", got, err, nu)
			}
			if err := got.UnmarshalText(data); err == nil {
				t.Errorf("UnmarshalText accepted edited bytes %q", data)
			}
		})
	}
}

func TestNullUUIDRoundTrip(t *testing.T) {
	id := MustParse("12345678-abcd-1234-abcd-0123456789ab")
	for _, codec := range []struct {
		name      string
		marshal   func(NullUUID) ([]byte, error)
		unmarshal func(*NullUUID, []byte) error
		malformed []byte
	}{
		{"text", NullUUID.MarshalText, (*NullUUID).UnmarshalText, []byte("NULL")},
		{"binary", NullUUID.MarshalBinary, (*NullUUID).UnmarshalBinary, []byte{0}},
	} {
		t.Run(codec.name, func(t *testing.T) {
			for _, tc := range []struct {
				name string
				want NullUUID
			}{
				{"invalid", NullUUID{}},
				{"valid", NullUUID{UUID: id, Valid: true}},
				{"valid zero UUID", NullUUID{UUID: Nil, Valid: true}},
			} {
				t.Run(tc.name, func(t *testing.T) {
					data, err := codec.marshal(tc.want)
					if err != nil {
						t.Fatal(err)
					}
					// Decoding an absent value must also clear a reused receiver.
					got := NullUUID{UUID: id, Valid: true}
					if err := codec.unmarshal(&got, data); err != nil {
						t.Fatal(err)
					}
					if got != tc.want {
						t.Fatalf("round trip got %+v, want %+v", got, tc.want)
					}
				})
			}
			var got NullUUID
			if err := codec.unmarshal(&got, codec.malformed); err == nil {
				t.Errorf("accepted malformed %s data %q", codec.name, codec.malformed)
			}
		})
	}
}

func TestNullUUIDMarshalBinary(t *testing.T) {
	tests := []struct {
		nullUUID NullUUID
	}{
		{
			nullUUID: NullUUID{},
		},
		{
			nullUUID: NullUUID{
				UUID:  MustParse("12345678-abcd-1234-abcd-0123456789ab"),
				Valid: true,
			},
		},
	}
	for _, test := range tests {
		var uBinary []byte
		var uErr error
		nuBinary, nuErr := test.nullUUID.MarshalBinary()
		if test.nullUUID.Valid {
			uBinary, uErr = test.nullUUID.UUID.MarshalBinary()
		} else {
			uBinary = []byte(nil)
		}
		if nuErr != uErr {
			t.Errorf("expected error %e, got %e", nuErr, uErr)
		}
		if !bytes.Equal(nuBinary, uBinary) {
			t.Errorf("expected binary data %s, got %s", string(nuBinary), string(uBinary))
		}
	}
}

func TestNullUUIDMarshalJSON(t *testing.T) {
	jsonNull, _ := json.Marshal(nil)
	jsonUUID, _ := json.Marshal(MustParse("12345678-abcd-1234-abcd-0123456789ab"))
	tests := []struct {
		nullUUID    NullUUID
		expected    []byte
		expectedErr error
	}{
		{
			nullUUID:    NullUUID{},
			expected:    jsonNull,
			expectedErr: nil,
		},
		{
			nullUUID: NullUUID{
				UUID:  MustParse(string(jsonUUID)),
				Valid: true,
			},
			expected:    []byte(`"12345678-abcd-1234-abcd-0123456789ab"`),
			expectedErr: nil,
		},
	}
	for _, test := range tests {
		data, err := json.Marshal(&test.nullUUID)
		if err != test.expectedErr {
			t.Errorf("expected error %e, got %e", test.expectedErr, err)
		}
		if !bytes.Equal(data, test.expected) {
			t.Errorf("expected json data %s, got %s", string(test.expected), string(data))
		}
	}
}

func TestNullUUIDUnmarshalJSON(t *testing.T) {
	jsonNull, _ := json.Marshal(nil)
	jsonUUID, _ := json.Marshal(MustParse("12345678-abcd-1234-abcd-0123456789ab"))

	var nu NullUUID
	err := json.Unmarshal(jsonNull, &nu)
	if err != nil || nu.Valid {
		t.Errorf("expected nil when unmarshalling null, got %s", err)
	}
	err = json.Unmarshal(jsonUUID, &nu)
	if err != nil || !nu.Valid {
		t.Errorf("expected nil when unmarshalling null, got %s", err)
	}
}
