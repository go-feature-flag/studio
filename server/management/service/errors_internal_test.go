package service

import (
	"errors"
	"net/url"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/gofeatureflag/flag-management-system/server/management/repository"
	"github.com/stretchr/testify/assert"
)

func TestWriteError(t *testing.T) {
	other := errors.New("boom")
	tests := []struct {
		name string
		in   error
		want error
	}{
		{"not found", repository.ErrNotFound, ErrNotFound},
		{"user left the company", repository.ErrConflictOrNotFound, ErrNotFound},
		{"name taken", repository.ErrTeamNameTaken, ErrConflict},
		{"other errors pass through", other, other},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.ErrorIs(t, writeError(tt.in), tt.want)
		})
	}
	taken := writeError(repository.ErrFlagNameTaken)
	assert.ErrorIs(t, taken, repository.ErrFlagNameTaken, "the cause stays matchable")
	assert.Equal(t, repository.ErrFlagNameTaken.Error(), PublicMessage(taken))
	assert.Equal(t, "conflict: "+repository.ErrFlagNameTaken.Error(), taken.Error())
	assert.Empty(t, PublicMessage(other))
}

func FuzzValidateName(f *testing.F) {
	for _, seed := range []string{"Platform", " Core ", "", "   ", strings.Repeat("é", 120), strings.Repeat("x", 121)} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, in string) {
		name := in
		errs := validateName(&name, "name")
		assert.Equal(t, strings.TrimSpace(in), name, "trimmed in place")
		valid := name != "" && utf8.RuneCountInString(name) <= maxNameLength
		if valid {
			assert.Nil(t, errs)
			return
		}
		if assert.Len(t, errs, 1) {
			assert.Equal(t, "name", errs[0].Field)
		}
	})
}

func FuzzValidateRelayProxyURL(f *testing.F) {
	for _, seed := range []string{
		"", " ", "https://relay.acme.com", " http://relay:1031/proxy ", "ftp://relay", "relay.acme.com",
		"https://relay.acme.com/?q=1", "https://relay.acme.com/#top", `https://relay.acme.com/"x"`,
		`https://relay.acme.com/a\b`, "https://relay.acme.com/$x", "https://relay.acme.com/`x`",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, in string) {
		raw := in
		errs := validateRelayProxyURL(&raw)
		assert.Equal(t, strings.TrimSpace(in), raw, "trimmed in place")
		if errs != nil {
			if assert.Len(t, errs, 1) {
				assert.Equal(t, "relayProxyUrl", errs[0].Field)
			}
			return
		}
		assert.False(t, strings.ContainsAny(raw, relayProxyURLForbidden), "accepted %q", raw)
		if raw != "" {
			u, err := url.Parse(raw)
			if assert.NoError(t, err) {
				assert.Contains(t, []string{"http", "https"}, u.Scheme)
			}
		}
	})
}
