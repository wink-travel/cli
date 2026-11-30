// Package account finds the accounts (managing entities) a person acts in.
package account

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/wink-travel/cli/internal/api"
	"github.com/wink-travel/cli/internal/clierr"
)

const (
	basePath = "/api/managing-entity/"
	listPath = basePath + "list"
)

// Account is what wink shows of an account. The platform sends much more.
type Account struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	UniqueID string `json:"uniqueId"`
	Type     string `json:"type"`
	Status   string `json:"status"`
}

// Doer sends a request to the platform. *api.Client is one.
type Doer interface {
	Do(context.Context, api.Request) (*api.Response, error)
}

var uuid = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// IsID reports whether value has the form of an account id. Nothing else is put in a request path.
func IsID(value string) bool { return uuid.MatchString(value) }

func unexpected() error {
	return &clierr.Error{Code: clierr.General, Title: "Unexpected response",
		Detail: "the platform's answer about accounts is not what was expected"}
}

// List returns the accounts of the person, of one type when accountType is not "", by name.
func List(ctx context.Context, d Doer, accountType string) ([]Account, error) {
	request := api.Request{Path: listPath}
	if accountType != "" {
		request.Query = url.Values{"type": {accountType}}
	}
	response, err := d.Do(ctx, request)
	if err != nil {
		return nil, err
	}
	// "null" would decode into no accounts at all.
	var accounts []Account
	if !bytes.HasPrefix(bytes.TrimSpace(response.Body), []byte("[")) || json.Unmarshal(response.Body, &accounts) != nil {
		return nil, unexpected()
	}
	slices.SortFunc(accounts, func(a, b Account) int {
		return cmp.Or(strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), strings.Compare(a.ID, b.ID))
	})
	return accounts, nil
}

// Get returns one account, and everything the platform sent about it.
func Get(ctx context.Context, d Doer, id string) (Account, json.RawMessage, error) {
	if !IsID(id) {
		return Account{}, nil, unexpected()
	}
	response, err := d.Do(ctx, api.Request{Path: basePath + id})
	if err != nil {
		return Account{}, nil, err
	}
	var found Account
	if json.Unmarshal(response.Body, &found) != nil || found.ID == "" {
		return Account{}, nil, unexpected()
	}
	return found, json.RawMessage(response.Body), nil
}
