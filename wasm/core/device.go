//go:build js && wasm
// +build js,wasm

package core

import (
	"syscall/js"

	"github.com/james226/go-voxels/wasm/commands"
	"github.com/james226/go-voxels/wasm/descriptors"
	"github.com/james226/go-voxels/wasm/resources"
)

type Device struct {
	value js.Value
}

func (d *Device) CreateShaderModule(desc *descriptors.ShaderDescriptor) *resources.ShaderModule {
	return resources.NewShaderModule(d.value.Call("createShaderModule", desc.ToJS()))
}

func (d *Device) CreateRenderPipeline(desc *descriptors.PipelineDescriptor) *resources.RenderPipeline {
	return resources.NewRenderPipeline(d.value.Call("createRenderPipeline", desc.ToJS()))
}

func (d *Device) CreateCommandEncoder() *commands.CommandEncoder {
	return commands.NewCommandEncoder(d.value.Call("createCommandEncoder"))
}

func (d *Device) Queue() *Queue {
	return &Queue{value: d.value.Get("queue")}
}

func (d *Device) CreateBuffer(desc *descriptors.BufferDescriptor) *resources.Buffer {
	return resources.NewBuffer(d.value.Call("createBuffer", desc.ToJS()))
}

func (d *Device) CreateBindGroupLayout(desc *descriptors.BindGroupLayoutDescriptor) js.Value {
	return d.value.Call("createBindGroupLayout", desc.ToJS())
}

func (d *Device) CreatePipelineLayout(desc *descriptors.PipelineLayoutDescriptor) js.Value {
	return d.value.Call("createPipelineLayout", desc.ToJS())
}

func (d *Device) CreateComputePipeline(desc *descriptors.ComputePipelineDescriptor) js.Value {
	return d.value.Call("createComputePipeline", desc.ToJS())
}

func (d *Device) CreateBindGroup(desc *descriptors.BindGroupDescriptor) js.Value {
	return d.value.Call("createBindGroup", desc.ToJS())
}

func (d *Device) ToJS() js.Value {
	return d.value
}
