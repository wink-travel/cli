package credential

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"errors"
	"time"

	"github.com/wink-travel/cli/internal/config"
)

const (
	formatVersion      = 1
	keySize            = 32
	protectionKeychain = "keychain"
	protectionNone     = "none"
)

// These never quote the file, which may hold a token.
var (
	errUnreadable   = errors.New("the stored login cannot be read")
	errNewerVersion = errors.New("the stored login was written by a newer version of wink")
)

// envelope is the file on disk. Login is set without protection; Nonce and Data with it.
type envelope struct {
	Version    int     `json:"version"`
	Protection string  `json:"protection"`
	Nonce      []byte  `json:"nonce,omitempty"`
	Data       []byte  `json:"data,omitempty"`
	Login      *record `json:"login,omitempty"`
}

// record is a Login as stored, tokens in the clear. It must never be printed.
type record struct {
	Profile      string       `json:"profile"`
	Kind         Kind         `json:"kind"`
	AccessToken  string       `json:"accessToken"`
	RefreshToken string       `json:"refreshToken,omitempty"`
	Expiry       time.Time    `json:"expiry"`
	Scopes       []string     `json:"scopes,omitempty"`
	Hosts        config.Hosts `json:"hosts"`
	ClientID     string       `json:"clientId,omitempty"`
	ClientSecret string       `json:"clientSecret,omitempty"`
}

// encodeFile writes a login for the profile, encrypted when there is a key.
func encodeFile(profileID string, l Login, key []byte) ([]byte, error) {
	stored := record{
		Profile: profileID, Kind: l.Kind, AccessToken: l.AccessToken.Reveal(), RefreshToken: l.RefreshToken.Reveal(),
		Expiry: l.Expiry, Scopes: l.Scopes, Hosts: l.Hosts, ClientID: l.ClientID, ClientSecret: l.ClientSecret.Reveal(),
	}
	if key == nil {
		return json.Marshal(envelope{Version: formatVersion, Protection: protectionNone, Login: &stored}) //nolint:gosec // the file is the store
	}
	plain, err := json.Marshal(stored) //nolint:gosec // encrypted below
	if err != nil {
		return nil, err
	}
	sealer, err := newSealer(key)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, sealer.NonceSize())
	// rand.Read never fails.
	_, _ = rand.Read(nonce)
	return json.Marshal(envelope{
		Version: formatVersion, Protection: protectionKeychain,
		Nonce: nonce, Data: sealer.Seal(nil, nonce, plain, additionalData(profileID)),
	})
}

func newSealer(key []byte) (cipher.AEAD, error) {
	if len(key) != keySize {
		return nil, errUnreadable
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// additionalData ties encrypted data to its profile and format, so that a file cannot be moved.
func additionalData(profileID string) []byte {
	return []byte("wink-cli login v1 " + profileID)
}

func parseEnvelope(content []byte) (envelope, error) {
	// The version is looked at alone first: a newer format may not fit this one.
	var version struct {
		Version int `json:"version"`
	}
	if json.Unmarshal(content, &version) != nil {
		return envelope{}, errUnreadable
	}
	if version.Version > formatVersion {
		return envelope{}, errNewerVersion
	}
	var file envelope
	if version.Version != formatVersion || json.Unmarshal(content, &file) != nil ||
		file.Protection != protectionKeychain && file.Protection != protectionNone {
		return envelope{}, errUnreadable
	}
	return file, nil
}

// protectionOf says how a stored login is protected.
func protectionOf(content []byte) (string, error) {
	file, err := parseEnvelope(content)
	return file.Protection, err
}

// decodeFile reads the login of the profile. The key is needed when the file is encrypted.
func decodeFile(profileID string, content, key []byte) (Login, error) {
	file, err := parseEnvelope(content)
	if err != nil {
		return Login{}, err
	}
	stored := file.Login
	if file.Protection == protectionKeychain {
		if stored, err = open(profileID, file, key); err != nil {
			return Login{}, err
		}
	}
	if stored == nil || stored.Profile != profileID || stored.Kind != Device && stored.Kind != ClientCredentials {
		return Login{}, errUnreadable
	}
	return Login{
		Kind: stored.Kind, AccessToken: Secret(stored.AccessToken), RefreshToken: Secret(stored.RefreshToken),
		Expiry: stored.Expiry, Scopes: stored.Scopes, Hosts: stored.Hosts,
		ClientID: stored.ClientID, ClientSecret: Secret(stored.ClientSecret),
	}, nil
}

func open(profileID string, file envelope, key []byte) (*record, error) {
	sealer, err := newSealer(key)
	if err != nil || len(file.Nonce) != sealer.NonceSize() {
		return nil, errUnreadable
	}
	plain, err := sealer.Open(nil, file.Nonce, file.Data, additionalData(profileID))
	if err != nil {
		return nil, errUnreadable
	}
	var stored record
	if json.Unmarshal(plain, &stored) != nil {
		return nil, errUnreadable
	}
	return &stored, nil
}
