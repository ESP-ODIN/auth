package handler

import (
	"errors"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

func invalidFieldNames(err error, model any) []string {
	var ve validator.ValidationErrors
	if !errors.As(err, &ve) {
		return nil
	}

	t := reflect.TypeOf(model)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	jsonTag := make(map[string]string, t.NumField())
	for i := range t.NumField() {
		f := t.Field(i)
		if tag, _, _ := strings.Cut(f.Tag.Get("json"), ","); tag != "" && tag != "-" {
			jsonTag[f.Name] = tag
		}
	}

	seen := make(map[string]bool)
	var fields []string
	for _, fe := range ve {
		name := jsonTag[fe.Field()]
		if name == "" {
			name = fe.Field()
		}
		if !seen[name] {
			seen[name] = true
			fields = append(fields, name)
		}
	}
	return fields
}
