//go:build js && wasm
// +build js,wasm

package core

import (
	"syscall/js"

	"github.com/james226/go-voxels/wasm/resources"
)

type Context struct {
	value js.Value
}

func NewContext(canvas js.Value) *Context {
	return &Context{value: canvas.Call("getContext", "webgpu")}
}

func (c *Context) Configure(config ContextConfig) {
	c.value.Call("configure", config.ToJS())
}

func (c *Context) GetCurrentTexture() *resources.Texture {
	return resources.NewTexture(c.value.Call("getCurrentTexture"))
}
