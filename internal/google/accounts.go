package google

import (
	"encoding/json"
	"fmt"
	"slices"
)

// Secrets keeps one text where other users of the machine cannot read it. Load gives an empty text when there is none.
type Secrets interface {
	Load() (string, error)
	Save(text string) error
}

// Accounts keeps the sign-ins of the user.
type Accounts struct {
	secrets Secrets
}

func NewAccounts(secrets Secrets) *Accounts {
	return &Accounts{secrets: secrets}
}

func (a *Accounts) List() ([]Account, error) {
	text, err := a.secrets.Load()
	if err != nil || text == "" {
		return nil, err
	}
	var accounts []Account
	if err := json.Unmarshal([]byte(text), &accounts); err != nil {
		return nil, fmt.Errorf("read the Google accounts: %w", err)
	}
	return accounts, nil
}

// Put adds an account, or replaces the one with the same email address.
func (a *Accounts) Put(account Account) error {
	accounts, err := a.List()
	if err != nil {
		return err
	}
	accounts = slices.DeleteFunc(accounts, func(other Account) bool { return other.Email == account.Email })
	return a.save(append(accounts, account))
}

// Remove tells whether the account was there.
func (a *Accounts) Remove(email string) (bool, error) {
	accounts, err := a.List()
	if err != nil {
		return false, err
	}
	left := slices.DeleteFunc(slices.Clone(accounts), func(other Account) bool { return other.Email == email })
	if len(left) == len(accounts) {
		return false, nil
	}
	return true, a.save(left)
}

func (a *Accounts) save(accounts []Account) error {
	data, err := json.Marshal(accounts)
	if err != nil {
		return err
	}
	return a.secrets.Save(string(data))
}
