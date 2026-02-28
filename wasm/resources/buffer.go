//go:build js && wasm
// +build js,wasm

package resources

import "syscall/js"

type Buffer struct {
	value js.Value
}

func NewBuffer(value js.Value) *Buffer {
	return &Buffer{value: value}
}

type MapAsyncResult struct {
	Error error
}

func (b *Buffer) MapAsync(mode BufferUsage) <-chan MapAsyncResult {
	resultChan := make(chan MapAsyncResult, 1)
	promise := b.value.Call("mapAsync", uint64(mode))

	promise.Call("then", js.FuncOf(func(this js.Value, args []js.Value) any {
		resultChan <- MapAsyncResult{Error: nil}
		return nil
	})).Call("catch", js.FuncOf(func(this js.Value, args []js.Value) any {
		err := js.Error{Value: args[0]}
		resultChan <- MapAsyncResult{Error: err}
		return nil
	}))

	return resultChan
}

func (b *Buffer) GetMappedRange(offset, size int) js.Value {
	return b.value.Call("getMappedRange", offset, size)
}

func (b *Buffer) Unmap() {
	b.value.Call("unmap")
}

func (b *Buffer) ToJS() js.Value {
	return b.value
}
