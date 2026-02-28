//go:build js && wasm
// +build js,wasm

package descriptors

// ShaderStage represents WebGPU shader stage visibility flags
type ShaderStage int

const (
	ShaderStageVertex   ShaderStage = 0x0001
	ShaderStageFragment ShaderStage = 0x0002
	ShaderStageCompute  ShaderStage = 0x0004
)
