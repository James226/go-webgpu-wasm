//go:build js && wasm
// +build js,wasm

package core

import (
	"syscall/js"
)

type ContextConfig struct {
	Device *Device
	Format js.Value
}

func (c *ContextConfig) ToJS() any {
	return map[string]any{
		"device": c.Device.ToJS(),
		"format": c.Format,
	}
}
