//go:build wasm

package webgl

import "syscall/js"

// Invokes a method bound by bind_function(). Missing methods return Undefined.
func invoke_function(method js.Value, args ...any) js.Value {

	if method.IsUndefined() {
		return js.Undefined()
	}

	return method.Invoke(args...)

}
