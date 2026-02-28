//go:build js && wasm
// +build js,wasm

package descriptors

type BindGroupLayoutDescriptor struct {
	Entries []BindGroupLayoutEntry
}

type BindGroupLayoutEntry struct {
	Binding    int
	Visibility ShaderStage
	Buffer     BufferBindingLayout
}

type BufferBindingLayout struct {
	Type string
}

func (d *BindGroupLayoutDescriptor) ToJS() any {
	entries := make([]any, len(d.Entries))
	for i, entry := range d.Entries {
		entries[i] = entry.ToJS()
	}
	return map[string]any{
		"entries": entries,
	}
}

func (e *BindGroupLayoutEntry) ToJS() any {
	return map[string]any{
		"binding":    e.Binding,
		"visibility": uint64(e.Visibility),
		"buffer":     e.Buffer.ToJS(),
	}
}

func (b *BufferBindingLayout) ToJS() any {
	return map[string]any{
		"type": b.Type,
	}
}
