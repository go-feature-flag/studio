package service

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/gofeatureflag/flag-management-system/server/management/model"
)

// validateName trims a team, flagset or company name in place and rejects it
// when empty or longer than 120 characters, so create and update enforce the
// same rules. field names the request field in the error.
func validateName(name *string, field string) model.ValidationErrors {
	*name = strings.TrimSpace(*name)
	if *name == "" {
		return model.ValidationErrors{{Field: field, Message: field + " is required"}}
	}
	if utf8.RuneCountInString(*name) > maxNameLength {
		msg := fmt.Sprintf("%s must be at most %d characters", field, maxNameLength)
		return model.ValidationErrors{{Field: field, Message: msg}}
	}
	return nil
}

const maxNameLength = 120

// validateRelayProxyURL trims the company relay proxy URL in place: "" (unset,
// the code samples keep their placeholder) or an http(s) base URL. The code
// samples paste it into double-quoted strings, so it can't hold a character
// that ends or interpolates a string in one of their languages; providers
// append their own paths, so a query or fragment is never needed either.
func validateRelayProxyURL(raw *string) model.ValidationErrors {
	if *raw = strings.TrimSpace(*raw); *raw == "" {
		return nil
	}
	if errs := validateHTTPURL(raw, "relayProxyUrl"); errs != nil {
		return errs
	}
	if strings.ContainsAny(*raw, relayProxyURLForbidden) {
		msg := "relayProxyUrl must not contain a query, a fragment or any of \" \\ $ `"
		return model.ValidationErrors{{Field: "relayProxyUrl", Message: msg}}
	}
	return nil
}

const relayProxyURLForbidden = "?#\"\\$`"

// validateConfigText trims an optional (nil: absent) free-form value sent to
// relay proxies and rejects control characters, which only break logs and
// notifier messages, and values over maxLen characters. Empty is allowed: it
// unsets the option.
func validateConfigText(s *string, field string, maxLen int) model.ValidationErrors {
	if s == nil {
		return nil
	}
	*s = strings.TrimSpace(*s)
	if strings.ContainsFunc(*s, unicode.IsControl) || !utf8.ValidString(*s) {
		return model.ValidationErrors{{Field: field, Message: field + " must not contain control characters"}}
	}
	if utf8.RuneCountInString(*s) > maxLen {
		msg := fmt.Sprintf("%s must be at most %d characters", field, maxLen)
		return model.ValidationErrors{{Field: field, Message: msg}}
	}
	return nil
}

// changes reports whether an optional PATCH field (nil: absent) differs from
// the current value. Unchanged updates skip the write and the audit entry.
func changes[T comparable](field *T, current T) bool { return field != nil && *field != current }

// jsonChanges is changes for a JSON setting (empty: absent; null: clear). It
// compares values, not bytes: the column is jsonb, which normalizes formatting
// and key order. field has been validated as JSON already.
func jsonChanges(field, current json.RawMessage) bool {
	if len(field) == 0 {
		return false
	}
	var a, b any
	_ = json.Unmarshal(field, &a)
	if len(current) > 0 {
		_ = json.Unmarshal(current, &b)
	}
	return !reflect.DeepEqual(a, b)
}
