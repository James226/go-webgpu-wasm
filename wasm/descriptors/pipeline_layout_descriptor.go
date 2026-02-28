//go:build js && wasm
// +build js,wasm

package descriptors

import "syscall/js"

type PipelineLayoutDescriptor struct {
	BindGroupLayouts []js.Value
}

func (d *PipelineLayoutDescriptor) ToJS() any {
	var bindGroupLayouts []any
	for _, layout := range d.BindGroupLayouts {
		bindGroupLayouts = append(bindGroupLayouts, layout)
	}
	return map[string]any{
		"bindGroupLayouts": bindGroupLayouts,
	}
}
