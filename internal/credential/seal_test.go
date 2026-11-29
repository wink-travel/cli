package credential

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

const profileA, profileB = "0123456789abcdef0123456789abcdef", "fedcba9876543210fedcba9876543210"

var testKey = bytes.Repeat([]byte{7}, keySize)

func TestSealRoundTrip(t *testing.T) {
	for _, key := range [][]byte{testKey, nil} {
		first, err := encodeFile(profileA, testLogin(), key)
		if err != nil {
			t.Fatal(err)
		}
		second, err := encodeFile(profileA, testLogin(), key)
		if err != nil {
			t.Fatal(err)
		}
		got, err := decodeFile(profileA, first, key)
		if err != nil || !sameLogin(got, testLogin()) {
			t.Errorf("%+v, %v", got, err)
		}
		want := protectionKeychain
		if key == nil {
			want = protectionNone
		}
		if p, err := protectionOf(first); err != nil || p != want {
			t.Errorf("%q, %v", p, err)
		}
		if key != nil && (leaks(string(first)) || strings.Contains(string(first), "api.test") || bytes.Equal(first, second)) {
			t.Errorf("not sealed: %s", first)
		}
	}
}

func TestSealRefuses(t *testing.T) {
	sealed, err := encodeFile(profileA, testLogin(), testKey)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := encodeFile(profileA, testLogin(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var envelope map[string]any
	if err := json.Unmarshal(sealed, &envelope); err != nil {
		t.Fatal(err)
	}
	changed := func(name string, value any) []byte {
		copied := map[string]any{}
		for k, v := range envelope {
			copied[k] = v
		}
		copied[name] = value
		out, err := json.Marshal(copied)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	data, _ := envelope["data"].(string)
	flipped := "A" + data[1:]
	if flipped == data {
		flipped = "B" + data[1:]
	}
	tests := map[string]struct {
		profile string
		content []byte
		key     []byte
	}{
		"wrong key":             {profileA, sealed, bytes.Repeat([]byte{8}, keySize)},
		"short key":             {profileA, sealed, []byte("short")},
		"no key":                {profileA, sealed, nil},
		"another profile":       {profileB, sealed, testKey},
		"another profile plain": {profileB, plain, nil},
		"flipped":               {profileA, changed("data", flipped), testKey},
		"short nonce":           {profileA, changed("nonce", "AAAA"), testKey},
		"bad base64":            {profileA, changed("data", "!!!"), testKey},
		"truncated":             {profileA, sealed[:len(sealed)/2], testKey},
		"empty":                 {profileA, nil, testKey},
		"not json":              {profileA, []byte(fakeAccess), testKey},
		"unknown protection":    {profileA, changed("protection", "rot13"), testKey},
		"no version":            {profileA, changed("version", 0), testKey},
		"plain without a login": {profileA, []byte(`{"version":1,"protection":"none"}`), nil},
		"unknown kind":          {profileA, bytes.Replace(plain, []byte("device"), []byte("mystery"), 1), nil},
		"wrong types":           {profileA, []byte(`{"version":1,"protection":"none","login":"` + fakeAccess + `"}`), nil},
	}
	for name, tt := range tests {
		got, err := decodeFile(tt.profile, tt.content, tt.key)
		if err == nil || got.AccessToken != "" || errors.Is(err, errNewerVersion) || leaks(err.Error()) {
			t.Errorf("%s: %+v, %v", name, got, err)
		}
	}
	for _, content := range [][]byte{changed("version", 2), []byte(`{"version":99999999,"protection":"other"}`)} {
		if _, err := decodeFile(profileA, content, testKey); !errors.Is(err, errNewerVersion) {
			t.Errorf("%s: %v", content, err)
		}
		if _, err := protectionOf(content); !errors.Is(err, errNewerVersion) {
			t.Errorf("%s: %v", content, err)
		}
	}
}
