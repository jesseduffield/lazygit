//go:build !tinygo && !js

package colorful

// The database/sql integration is left out on TinyGo and js/wasm, where
// importing database/sql/driver pulls in crypto packages for no benefit.

import (
	"database/sql/driver"
	"fmt"
	"reflect"
)

type errUnsupportedType struct {
	got  interface{}
	want reflect.Type
}

func (hc *HexColor) Scan(value interface{}) error {
	switch v := value.(type) {
	case string:
		return hc.Decode(v)
	case []byte:
		return hc.Decode(string(v))
	default:
		return errUnsupportedType{got: reflect.TypeOf(value), want: reflect.TypeOf("")}
	}
}

func (hc HexColor) Value() (driver.Value, error) {
	return Color(hc).Hex(), nil
}

func (e errUnsupportedType) Error() string {
	return fmt.Sprintf("unsupported type: got %v, want a %s", e.got, e.want)
}
