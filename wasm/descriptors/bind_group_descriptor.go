//go:build js && wasm
// +build js,wasm

package descriptors

import (
	"syscall/js"

	"github.com/james226/go-voxels/wasm/resources"
)

type BindGroupDescriptor struct {
	Layout  js.Value
	Entries []BindGroupEntry
}

type BindGroupEntry struct {
	Binding  int
	Resource BindingResource
}

type BindingResource struct {
	Buffer *resources.Buffer
}

func (d *BindGroupDescriptor) ToJS() any {
	entries := make([]any, len(d.Entries))
	for i, entry := range d.Entries {
		entries[i] = entry.ToJS()
	}
	return map[string]any{
		"layout":  d.Layout,
		"entries": entries,
	}
}

func (e *BindGroupEntry) ToJS() any {
	return map[string]any{
		"binding":  e.Binding,
		"resource": e.Resource.ToJS(),
	}
}

func (r *BindingResource) ToJS() any {
	return map[string]any{
		"buffer": r.Buffer.ToJS(),
	}
}
