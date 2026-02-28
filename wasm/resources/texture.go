//go:build js && wasm
// +build js,wasm

package resources

import "syscall/js"

type Texture struct {
	value js.Value
}

func NewTexture(value js.Value) *Texture {
	return &Texture{value: value}
}

func (t *Texture) CreateView() *TextureView {
	return NewTextureView(t.value.Call("createView"))
}

type TextureView struct {
	value js.Value
}

func NewTextureView(value js.Value) *TextureView {
	return &TextureView{value: value}
}

func (t *TextureView) ToJS() any {
	return t.value
}
