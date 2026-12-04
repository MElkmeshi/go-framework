package rule

import (
	"slices"

	"go.laravel.com/validation"
)

var (
	// Required requires a field to be present and non-empty. Missing, null,
	// whitespace-only strings, and empty slices or maps fail. Zero numbers and
	// false booleans pass.
	Required = Check{name: "required", implicit: true, passes: filled}
	// Filled requires a field to be non-empty when the request includes it.
	// Omitted fields pass.
	Filled = Check{name: "filled", implicit: true, passes: func(f validation.Field) bool {
		return !f.Present || filled(f)
	}}
	// Present requires the request to include the field key, even if its value
	// is null or empty.
	Present = Check{name: "present", implicit: true, passes: present}
	// Missing requires the request to omit the field key entirely. Even a null
	// value fails.
	Missing = Check{name: "missing", implicit: true, passes: missing}
	// Prohibited requires the field to be missing or empty. Unlike other
	// presence rules, a Prohibited failure does not stop later rules on the
	// field from running.
	Prohibited = Check{name: "prohibited", passes: func(f validation.Field) bool {
		return !filled(f)
	}}
	// Accepted requires the field to be "yes", "on", "1", 1, true, or "true",
	// such as a checked terms-of-service checkbox.
	Accepted = Check{name: "accepted", implicit: true, passes: accepted}
	// Declined requires the field to be "no", "off", "0", 0, false, or "false".
	Declined = Check{name: "declined", implicit: true, passes: declined}
)

// Prohibits requires the fields pointed to by others to be missing or empty
// whenever this field is filled. Zero numbers and false booleans count as
// filled. It panics when called without a field.
//
//	rule.Field(&f.Email, rule.Prohibits(&f.Phone, &f.Username))
func Prohibits(others ...any) Check {
	if len(others) == 0 {
		panic("validation: rule.Prohibits requires at least one field")
	}

	return Check{
		name:      "prohibits",
		otherPtrs: slices.Clone(others),
		passesRefs: func(f validation.Field, otherPaths []string) bool {
			if !filled(f) {
				return true
			}
			for _, path := range otherPaths {
				if filled(f.Other(path)) {
					return false
				}
			}
			return true
		},
		replaceRefs: otherLabelsRef,
	}
}

func filled(f validation.Field) bool {
	return !f.Empty()
}

func present(f validation.Field) bool {
	return f.Present
}

func missing(f validation.Field) bool {
	return !f.Present
}

func accepted(f validation.Field) bool {
	return f.Value != nil && slices.Contains([]string{"yes", "on", "1", "true"}, f.String())
}

func declined(f validation.Field) bool {
	return f.Value != nil && slices.Contains([]string{"no", "off", "0", "false"}, f.String())
}
