//go:build js && wasm
// +build js,wasm

package descriptors

import "github.com/james226/go-voxels/wasm/resources"

type BufferDescriptor struct {
	Size  uint64
	Usage resources.BufferUsage
}

func (d *BufferDescriptor) ToJS() any {
	return map[string]any{
		"size":  d.Size,
		"usage": uint64(d.Usage),
	}
}
