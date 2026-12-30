package params

import (
	"fmt"
	"net/url"
	"reflect"
	"strings"
)

func Pack(ptr interface{}) (url.URL, error) {
	elem := reflect.ValueOf(ptr).Elem()
	if elem.Type().Kind() != reflect.Struct {
		return url.URL{}, fmt.Errorf("pack: %v is not a struct", ptr)
	}
	vals := &url.Values{}
	for i := 0; i < elem.NumField(); i++ {
		fInfo := elem.Type().Field(i)
		tag := fInfo.Tag
		name := tag.Get("http")
		if name == "" {
			name = strings.ToLower(fInfo.Name)
		}
		vals.Add(name, fmt.Sprintf("%v", elem.Field(i)))
	}
	return url.URL{RawQuery: vals.Encode()}, nil
}
