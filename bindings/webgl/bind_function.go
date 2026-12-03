//go:build wasm

package webgl

import "syscall/js"

// Binds a method so that invoking it does not need another property lookup.
func bind_function(value js.Value, name string) js.Value {

	method := value.Get(name)

	if method.IsNull() || method.IsUndefined() {
		return js.Undefined()
	}

	return method.Call("bind", value)

}
