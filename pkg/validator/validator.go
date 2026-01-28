package validator

import (
	"regexp"
	"strings"
)

var (
	emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
)

// ValidationError represents a validation error for a field
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidationErrors is a collection of validation errors
type ValidationErrors []ValidationError

// Add adds a new validation error
func (ve *ValidationErrors) Add(field, message string) {
	*ve = append(*ve, ValidationError{
		Field:   field,
		Message: message,
	})
}

// HasErrors returns true if there are validation errors
func (ve ValidationErrors) HasErrors() bool {
	return len(ve) > 0
}

// ToMap converts validation errors to a map
func (ve ValidationErrors) ToMap() map[string]string {
	result := make(map[string]string)
	for _, e := range ve {
		result[e.Field] = e.Message
	}
	return result
}

// Validator provides validation methods
type Validator struct {
	errors ValidationErrors
}

// New creates a new validator
func New() *Validator {
	return &Validator{
		errors: make(ValidationErrors, 0),
	}
}

// Required validates that a field is not empty
func (v *Validator) Required(field, value, message string) *Validator {
	if strings.TrimSpace(value) == "" {
		if message == "" {
			message = field + " is required"
		}
		v.errors.Add(field, message)
	}
	return v
}

// Email validates email format
func (v *Validator) Email(field, value, message string) *Validator {
	if value != "" && !emailRegex.MatchString(value) {
		if message == "" {
			message = field + " must be a valid email address"
		}
		v.errors.Add(field, message)
	}
	return v
}

// MinLength validates minimum length
func (v *Validator) MinLength(field, value string, min int, message string) *Validator {
	if len(value) > 0 && len(value) < min {
		if message == "" {
			message = field + " must be at least " + string(rune(min)) + " characters"
		}
		v.errors.Add(field, message)
	}
	return v
}

// MaxLength validates maximum length
func (v *Validator) MaxLength(field, value string, max int, message string) *Validator {
	if len(value) > max {
		if message == "" {
			message = field + " must not exceed " + string(rune(max)) + " characters"
		}
		v.errors.Add(field, message)
	}
	return v
}

// Match validates that two values match
func (v *Validator) Match(field, value1, value2, message string) *Validator {
	if value1 != value2 {
		if message == "" {
			message = field + " does not match"
		}
		v.errors.Add(field, message)
	}
	return v
}

// Custom adds a custom validation
func (v *Validator) Custom(field string, isValid bool, message string) *Validator {
	if !isValid {
		v.errors.Add(field, message)
	}
	return v
}

// Errors returns validation errors
func (v *Validator) Errors() ValidationErrors {
	return v.errors
}

// HasErrors returns true if there are validation errors
func (v *Validator) HasErrors() bool {
	return v.errors.HasErrors()
}

// Valid returns true if there are no validation errors
func (v *Validator) Valid() bool {
	return !v.errors.HasErrors()
}
