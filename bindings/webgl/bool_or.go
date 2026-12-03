//go:build wasm

package webgl

import "syscall/js"

// Returns a boolean property, or the fallback when it is not reported.
func bool_or(value js.Value, name string, fallback bool) bool {

	property := value.Get(name)

	if property.IsNull() || property.IsUndefined() {
		return fallback
	}

	return property.Bool()

}
