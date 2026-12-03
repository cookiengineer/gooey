//go:build wasm

package webgl

import "syscall/js"

// The specification defines only one Renderbuffer target.
const renderbuffer_target uint = 0x8D41

type Renderbuffer struct {
	Value *js.Value `json:"value"`
}

func ToRenderbuffer(value js.Value) *Renderbuffer {

	if value.IsNull() || value.IsUndefined() {
		return nil
	}

	var renderbuffer Renderbuffer

	renderbuffer.Value = &value

	return &renderbuffer

}
