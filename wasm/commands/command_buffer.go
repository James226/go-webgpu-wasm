//go:build js && wasm
// +build js,wasm

package commands

import "syscall/js"

type CommandBuffer struct {
	value js.Value
}

func (c *CommandBuffer) ToJS() js.Value {
	return c.value
}
