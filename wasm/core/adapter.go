//go:build js && wasm
// +build js,wasm

package core

import "syscall/js"

type Adapter struct {
	value js.Value
}

type DeviceResult struct {
	Device *Device
	Error  error
}

func (a *Adapter) RequestDevice() <-chan DeviceResult {
	resultChan := make(chan DeviceResult)
	promise := a.value.Call("requestDevice")

	promise.Call("then", js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		resultChan <- DeviceResult{Device: &Device{value: args[0]}}
		return nil
	}))

	promise.Call("catch", js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		resultChan <- DeviceResult{Error: js.Error{Value: args[0]}}
		return nil
	}))

	return resultChan
}
