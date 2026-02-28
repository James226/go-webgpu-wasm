//go:build js && wasm
// +build js,wasm

package commands

import "syscall/js"

type ComputePassEncoder struct {
	value js.Value
}

func (c *ComputePassEncoder) SetPipeline(pipeline js.Value) {
	c.value.Call("setPipeline", pipeline)
}

func (c *ComputePassEncoder) SetBindGroup(index int, bindGroup js.Value) {
	c.value.Call("setBindGroup", index, bindGroup)
}

func (c *ComputePassEncoder) DispatchWorkgroups(x, y, z int) {
	c.value.Call("dispatchWorkgroups", x, y, z)
}

func (c *ComputePassEncoder) End() {
	c.value.Call("end")
}
