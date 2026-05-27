package validate

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"
)

type Validator struct {
	validate *validator.Validate
}

func New() *Validator {
	validate := validator.New()
	validate.RegisterTagNameFunc(fieldNameFromTags)
	_ = validate.RegisterValidation("phone", validatePhone)
	_ = validate.RegisterValidation("slug", validateSlug)
	_ = validate.RegisterValidation("currency", validateCurrency)

	return &Validator{validate: validate}
}

func (v *Validator) Struct(value any) error {
	return v.validate.Struct(value)
}

func Errors(err error) map[string]string {
	validationErrors, ok := err.(validator.ValidationErrors)
	if !ok {
		return map[string]string{
			"error": err.Error(),
		}
	}

	out := make(map[string]string, len(validationErrors))
	for _, fieldErr := range validationErrors {
		fieldName := fieldErr.Field()
		if fieldName == "" {
			fieldName = toSnakeCase(fieldErr.StructField())
		}
		out[fieldName] = messageFor(fieldErr)
	}

	return out
}

func fieldNameFromTags(field reflect.StructField) string {
	for _, tagName := range []string{"json", "query", "params"} {
		tagValue := field.Tag.Get(tagName)
		if tagValue == "" {
			continue
		}

		name := strings.Split(tagValue, ",")[0]
		if name != "" && name != "-" {
			return name
		}
	}

	return toSnakeCase(field.Name)
}

func messageFor(fieldErr validator.FieldError) string {
	switch fieldErr.Tag() {
	case "required":
		return "is required"
	case "email":
		return "must be a valid email address"
	case "min":
		return fmt.Sprintf("must be at least %s", fieldErr.Param())
	case "max":
		return fmt.Sprintf("must be at most %s", fieldErr.Param())
	case "len":
		return fmt.Sprintf("must be exactly %s characters", fieldErr.Param())
	case "oneof":
		return fmt.Sprintf("must be one of: %s", fieldErr.Param())
	case "url":
		return "must be a valid URL"
	case "uuid4":
		return "must be a valid UUID"
	case "gte":
		return fmt.Sprintf("must be greater than or equal to %s", fieldErr.Param())
	case "lte":
		return fmt.Sprintf("must be less than or equal to %s", fieldErr.Param())
	case "phone":
		return "must be a valid phone number"
	case "slug":
		return "must use lowercase letters, numbers, and hyphens"
	case "currency":
		return "must be a 3-letter currency code"
	default:
		return fmt.Sprintf("failed on '%s' rule", fieldErr.Tag())
	}
}

func toSnakeCase(value string) string {
	var builder strings.Builder

	for idx, r := range value {
		if idx > 0 && r >= 'A' && r <= 'Z' {
			builder.WriteByte('_')
		}
		builder.WriteRune(r)
	}

	return strings.ToLower(builder.String())
}

var (
	phonePattern    = regexp.MustCompile(`^\+?[0-9\s().-]{7,20}$`)
	slugPattern     = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	currencyPattern = regexp.MustCompile(`(?i)^[a-z]{3}$`)
)

func validatePhone(fl validator.FieldLevel) bool {
	value := strings.TrimSpace(fl.Field().String())
	if value == "" {
		return true
	}

	return phonePattern.MatchString(value)
}

func validateSlug(fl validator.FieldLevel) bool {
	value := strings.TrimSpace(fl.Field().String())
	if value == "" {
		return true
	}

	return slugPattern.MatchString(value)
}

func validateCurrency(fl validator.FieldLevel) bool {
	value := strings.TrimSpace(fl.Field().String())
	if value == "" {
		return true
	}

	return currencyPattern.MatchString(value)
}
