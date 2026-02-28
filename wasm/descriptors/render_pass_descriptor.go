//go:build js && wasm
// +build js,wasm

package descriptors

import (
	"syscall/js"

	"github.com/james226/go-voxels/wasm/resources"
)

type ClearValue struct {
	R float64
	G float64
	B float64
	A float64
}

func (c ClearValue) ToJS() js.Value {
	obj := js.Global().Get("Object").New()
	obj.Set("r", c.R)
	obj.Set("g", c.G)
	obj.Set("b", c.B)
	obj.Set("a", c.A)
	return obj
}

type ColorAttachment struct {
	View       *resources.TextureView
	ClearValue ClearValue
	LoadOp     string
	StoreOp    string
}

func (c ColorAttachment) ToJS() any {
	return map[string]any{
		"view":       c.View.ToJS(),
		"clearValue": c.ClearValue.ToJS(),
		"loadOp":     c.LoadOp,
		"storeOp":    c.StoreOp,
	}
}

type RenderPassDescriptor struct {
	ColorAttachments []ColorAttachment
}

func (r RenderPassDescriptor) ToJS() any {
	var attachments []any
	for _, attachment := range r.ColorAttachments {
		attachments = append(attachments, attachment.ToJS())
	}
	return map[string]any{
		"colorAttachments": attachments,
	}
}
