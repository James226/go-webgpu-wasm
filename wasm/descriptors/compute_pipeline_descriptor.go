//go:build js && wasm
// +build js,wasm

package descriptors

import (
	"syscall/js"

	"github.com/james226/go-voxels/wasm/resources"
)

type ComputePipelineDescriptor struct {
	Layout  js.Value
	Compute ComputeStage
}

type ComputeStage struct {
	Module     *resources.ShaderModule
	EntryPoint string
}

func (d *ComputePipelineDescriptor) ToJS() any {
	return map[string]any{
		"layout":  d.Layout,
		"compute": d.Compute.ToJS(),
	}
}

func (c *ComputeStage) ToJS() any {
	return map[string]any{
		"module":     c.Module.ToJS(),
		"entryPoint": c.EntryPoint,
	}
}
