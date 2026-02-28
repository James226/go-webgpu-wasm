//go:build js && wasm
// +build js,wasm

package descriptors

import (
	"syscall/js"

	"github.com/james226/go-voxels/wasm/resources"
)

type VertexState struct {
	Module     *resources.ShaderModule
	EntryPoint string
}

func (v *VertexState) ToJS() any {
	return map[string]any{
		"module":     v.Module.ToJS(),
		"entryPoint": v.EntryPoint,
	}
}

type ColorTargetState struct {
	Format js.Value
}

func (c *ColorTargetState) ToJS() any {
	return map[string]any{
		"format": c.Format,
	}
}

type FragmentState struct {
	Module     *resources.ShaderModule
	EntryPoint string
	Targets    []ColorTargetState
}

func (f *FragmentState) ToJS() any {
	var targets []any
	for _, target := range f.Targets {
		targets = append(targets, target.ToJS())
	}
	return map[string]any{
		"module":     f.Module.ToJS(),
		"entryPoint": f.EntryPoint,
		"targets":    targets,
	}
}

type PrimitiveState struct {
	Topology string
}

func (p *PrimitiveState) ToJS() any {
	return map[string]any{
		"topology": p.Topology,
	}
}

type PipelineDescriptor struct {
	Vertex    VertexState
	Fragment  FragmentState
	Layout    string
	Primitive PrimitiveState
}

func (p *PipelineDescriptor) ToJS() any {
	return map[string]any{
		"vertex":    p.Vertex.ToJS(),
		"fragment":  p.Fragment.ToJS(),
		"layout":    p.Layout,
		"primitive": p.Primitive.ToJS(),
	}
}
