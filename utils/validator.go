package utils

import (
	"strings"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

// ValidateStruct returns a human-readable error string or nil.
func ValidateStruct(s interface{}) string {
	err := validate.Struct(s)
	if err == nil {
		return ""
	}

	var errs []string
	for _, e := range err.(validator.ValidationErrors) {
		errs = append(errs, e.Field()+": "+e.Tag())
	}
	return strings.Join(errs, ", ")
}
