package params

import (
	"fmt"
	"net/http"
	"reflect"
	"strconv"
	"strings"
)

var rules = []struct {
	op    string
	desc  string
	funct func(v, limit int64) bool
}{
	{"lte", "less than or equal to", func(v, limit int64) bool { return v <= limit }},
	{"lt", "less than", func(v, limit int64) bool { return v < limit }},
	{"gte", "greater than or equal to", func(v, limit int64) bool { return v >= limit }},
	{"gt", "greater than", func(v, limit int64) bool { return v > limit }},
}

// validateParams checks val against one validation rule, such as
// "lt10" (val < 10) or "lte10" (val <= 10). An empty rule always passes.
func validateParams(rule string, val interface{}) error {
	if rule == "" {
		return nil
	}
	for _, r := range rules {
		limitText, found := strings.CutPrefix(rule, r.op)
		if !found {
			continue
		}
		limit, err := strconv.ParseInt(limitText, 10, 64)
		if err != nil {
			return fmt.Errorf("rule %q: invalid limit %q", rule, limitText)
		}
		v, isInt := val.(int)
		if !isInt {
			return fmt.Errorf("rule %q: value %v (%T) is not an int", rule, val, val)
		}
		if !r.funct(int64(v), limit) {
			return fmt.Errorf("%d is not %s %d", v, r.desc, limit)
		}
		return nil
	}
	return fmt.Errorf("unknown validation rule %q", rule)
}

//!+Unpack

// Unpack populates the fields of the struct pointed to by ptr
// from the HTTP request parameters in req.
func Unpack(req *http.Request, ptr interface{}) error {
	if err := req.ParseForm(); err != nil {
		return err
	}

	// Build map of fields keyed by effective name.
	fields := make(map[string]reflect.Value)
	rules := make(map[string]string)
	v := reflect.ValueOf(ptr).Elem() // the struct variable
	for i := 0; i < v.NumField(); i++ {
		fieldInfo := v.Type().Field(i) // a reflect.StructField
		tag := fieldInfo.Tag           // a reflect.StructTag
		name := tag.Get("http")
		if name == "" {
			name = strings.ToLower(fieldInfo.Name)
		}
		rules[name] = tag.Get("validate")
		fields[name] = v.Field(i)
	}

	// Update struct field for each parameter in the request.
	for name, values := range req.Form {
		f := fields[name]
		if !f.IsValid() {
			continue // ignore unrecognized HTTP parameters
		}
		for _, value := range values {
			if f.Kind() == reflect.Slice {
				elem := reflect.New(f.Type().Elem()).Elem()
				if err := populate(elem, value); err != nil {
					return fmt.Errorf("%s: %v", name, err)
				}
				f.Set(reflect.Append(f, elem))
			} else {
				if err := populate(f, value); err != nil {
					return fmt.Errorf("%s: %v", name, err)
				}
			}
			if err := validateParams(rules[name], f.Interface()); err != nil {
				return fmt.Errorf("%s: %v", name, err)
			}
		}
	}
	return nil
}

//!-Unpack

// !+populate
func populate(v reflect.Value, value string) error {
	switch v.Kind() {
	case reflect.String:
		v.SetString(value)

	case reflect.Int:
		i, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return err
		}
		v.SetInt(i)

	case reflect.Bool:
		b, err := strconv.ParseBool(value)
		if err != nil {
			return err
		}
		v.SetBool(b)

	default:
		return fmt.Errorf("unsupported kind %s", v.Type())
	}
	return nil
}

//!-populate
