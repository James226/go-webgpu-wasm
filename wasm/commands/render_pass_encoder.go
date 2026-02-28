//go:build js && wasm
// +build js,wasm

package commands

import (
	"syscall/js"

	"github.com/james226/go-voxels/wasm/resources"
)

type RenderPassEncoder struct {
	value js.Value
}

func (r *RenderPassEncoder) SetPipeline(pipeline *resources.RenderPipeline) {
	r.value.Call("setPipeline", pipeline.ToJS())
}

func (r *RenderPassEncoder) Draw(vertexCount, instanceCount, firstVertex, firstInstance int) {
	r.value.Call("draw", vertexCount, instanceCount, firstVertex, firstInstance)
}

func (r *RenderPassEncoder) End() {
	r.value.Call("end")
}
