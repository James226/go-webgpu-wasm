//go:build js && wasm
// +build js,wasm

package resources

import "syscall/js"

type RenderPipeline struct {
	value js.Value
}

func NewRenderPipeline(value js.Value) *RenderPipeline {
	return &RenderPipeline{value: value}
}

func (r *RenderPipeline) ToJS() js.Value {
	return r.value
}
