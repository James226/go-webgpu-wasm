//go:build js && wasm
// +build js,wasm

package core

import (
	"syscall/js"

	"github.com/james226/go-voxels/wasm/commands"
	"github.com/james226/go-voxels/wasm/resources"
)

type Queue struct {
	value js.Value
}

func (q *Queue) Submit(commandBuffers ...*commands.CommandBuffer) {
	var buffers []any
	for _, buffer := range commandBuffers {
		buffers = append(buffers, buffer.ToJS())
	}
	q.value.Call("submit", buffers)
}

func (q *Queue) WriteBuffer(buffer *resources.Buffer, offset int, data []float32) {
	// Convert float32 slice to JavaScript array
	jsArray := js.Global().Get("Float32Array").New(len(data))
	for i, v := range data {
		jsArray.SetIndex(i, v)
	}
	q.value.Call("writeBuffer", buffer.ToJS(), offset, jsArray)
}
