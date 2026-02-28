//go:build js && wasm
// +build js,wasm

package core

import (
	"syscall/js"
)

type GPU struct {
	value js.Value
}

type AdapterResult struct {
	Adapter *Adapter
	Error   error
}

func NewGPU() *GPU {
	gpu := js.Global().Get("navigator").Get("gpu")
	if gpu.IsUndefined() {
		return nil
	}
	return &GPU{value: gpu}
}

func (g *GPU) RequestAdapter() <-chan AdapterResult {
	resultChan := make(chan AdapterResult)
	promise := g.value.Call("requestAdapter")

	promise.Call("then", js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		resultChan <- AdapterResult{Adapter: &Adapter{value: args[0]}}
		return nil
	}))

	promise.Call("catch", js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		resultChan <- AdapterResult{Error: js.Error{Value: args[0]}}
		return nil
	}))

	return resultChan
}

func (g *GPU) GetPreferredCanvasFormat() js.Value {
	return g.value.Call("getPreferredCanvasFormat")
}
