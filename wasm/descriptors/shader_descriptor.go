//go:build js && wasm
// +build js,wasm

package descriptors

type ShaderDescriptor struct {
	Code string
}

func (s ShaderDescriptor) ToJS() any {
	return map[string]any{
		"code": s.Code,
	}
}
