//go:build js && wasm
// +build js,wasm

package commands

import (
	"syscall/js"

	"github.com/james226/go-voxels/wasm/descriptors"
	"github.com/james226/go-voxels/wasm/resources"
)

type CommandEncoder struct {
	value js.Value
}

func NewCommandEncoder(value js.Value) *CommandEncoder {
	return &CommandEncoder{value: value}
}

func (c *CommandEncoder) BeginRenderPass(desc descriptors.RenderPassDescriptor) *RenderPassEncoder {
	return &RenderPassEncoder{value: c.value.Call("beginRenderPass", desc.ToJS())}
}

func (c *CommandEncoder) Finish() *CommandBuffer {
	return &CommandBuffer{value: c.value.Call("finish")}
}

func (c *CommandEncoder) BeginComputePass() *ComputePassEncoder {
	return &ComputePassEncoder{value: c.value.Call("beginComputePass")}
}

func (c *CommandEncoder) CopyBufferToBuffer(src *resources.Buffer, srcOffset int, dst *resources.Buffer, dstOffset int, size int) {
	c.value.Call("copyBufferToBuffer", src.ToJS(), srcOffset, dst.ToJS(), dstOffset, size)
}
