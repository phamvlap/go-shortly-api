package validate

import (
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

var v = newValidator()

func newValidator() *validator.Validate {
	v := validator.New()

	v.RegisterTagNameFunc(func(field reflect.StructField) string {
		// Use the JSON tag name for error messages instead of the struct field name
		name := strings.SplitN(field.Tag.Get("json"), ",", 2)[0]

		// If the JSON tag is "-", return an empty string to ignore the field in error messages
		if name == "-" {
			return ""
		}
		return name
	})

	return v
}

func Struct(s any) error {
	return v.Struct(s)
}
