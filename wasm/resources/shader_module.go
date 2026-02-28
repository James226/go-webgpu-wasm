//go:build js && wasm
// +build js,wasm

package resources

import "syscall/js"

type ShaderModule struct {
	value js.Value
}

func NewShaderModule(value js.Value) *ShaderModule {
	return &ShaderModule{value: value}
}

func (s *ShaderModule) ToJS() js.Value {
	return s.value
}
