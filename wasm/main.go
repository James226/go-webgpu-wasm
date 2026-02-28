//go:build js && wasm
// +build js,wasm

package main

import (
	_ "embed"
	"syscall/js"

	"github.com/james226/go-voxels/wasm/core"
	"github.com/james226/go-voxels/wasm/descriptors"
	"github.com/james226/go-voxels/wasm/resources"
)

//go:embed shaders/shader.wgsl
var shaderCode string

//go:embed shaders/compute.wgsl
var computeShaderCode string

func runComputeShader(device *core.Device, logger *core.Logger) {
	// Create compute shader module
	computeShaderDesc := descriptors.ShaderDescriptor{
		Code: computeShaderCode,
	}
	computeModule := device.CreateShaderModule(&computeShaderDesc)

	// Create buffers
	// Input buffer 1
	input1Data := []float32{5.0}
	input1Buffer := device.CreateBuffer(&descriptors.BufferDescriptor{
		Size:  4,
		Usage: resources.BufferUsageStorage | resources.BufferUsageCopyDst,
	})

	// Input buffer 2
	input2Data := []float32{7.0}
	input2Buffer := device.CreateBuffer(&descriptors.BufferDescriptor{
		Size:  4,
		Usage: resources.BufferUsageStorage | resources.BufferUsageCopyDst,
	})

	// Output buffer
	outputBuffer := device.CreateBuffer(&descriptors.BufferDescriptor{
		Size:  4,
		Usage: resources.BufferUsageStorage | resources.BufferUsageCopySrc,
	})

	// Read buffer for results
	readBuffer := device.CreateBuffer(&descriptors.BufferDescriptor{
		Size:  4,
		Usage: resources.BufferUsageMapRead | resources.BufferUsageCopyDst,
	})

	// Write data to input buffers
	device.Queue().WriteBuffer(input1Buffer, 0, input1Data)
	device.Queue().WriteBuffer(input2Buffer, 0, input2Data)

	// Create bind group layout
	bindGroupLayout := device.CreateBindGroupLayout(&descriptors.BindGroupLayoutDescriptor{
		Entries: []descriptors.BindGroupLayoutEntry{
			{
				Binding:    0,
				Visibility: descriptors.ShaderStageCompute,
				Buffer: descriptors.BufferBindingLayout{
					Type: "read-only-storage",
				},
			},
			{
				Binding:    1,
				Visibility: descriptors.ShaderStageCompute,
				Buffer: descriptors.BufferBindingLayout{
					Type: "read-only-storage",
				},
			},
			{
				Binding:    2,
				Visibility: descriptors.ShaderStageCompute,
				Buffer: descriptors.BufferBindingLayout{
					Type: "storage",
				},
			},
		},
	})

	// Create pipeline layout
	pipelineLayout := device.CreatePipelineLayout(&descriptors.PipelineLayoutDescriptor{
		BindGroupLayouts: []js.Value{bindGroupLayout},
	})

	// Create compute pipeline
	computePipeline := device.CreateComputePipeline(&descriptors.ComputePipelineDescriptor{
		Layout: pipelineLayout,
		Compute: descriptors.ComputeStage{
			Module:     computeModule,
			EntryPoint: "main",
		},
	})

	// Create bind group
	bindGroup := device.CreateBindGroup(&descriptors.BindGroupDescriptor{
		Layout: bindGroupLayout,
		Entries: []descriptors.BindGroupEntry{
			{
				Binding:  0,
				Resource: descriptors.BindingResource{Buffer: input1Buffer},
			},
			{
				Binding:  1,
				Resource: descriptors.BindingResource{Buffer: input2Buffer},
			},
			{
				Binding:  2,
				Resource: descriptors.BindingResource{Buffer: outputBuffer},
			},
		},
	})

	// Create command encoder
	commandEncoder := device.CreateCommandEncoder()

	// Create compute pass
	computePass := commandEncoder.BeginComputePass()
	computePass.SetPipeline(computePipeline)
	computePass.SetBindGroup(0, bindGroup)
	computePass.DispatchWorkgroups(1, 1, 1)
	computePass.End()

	// Copy output to read buffer
	commandEncoder.CopyBufferToBuffer(outputBuffer, 0, readBuffer, 0, 4)

	// Submit
	device.Queue().Submit(commandEncoder.Finish())

	// Read result
	mapResult := <-readBuffer.MapAsync(resources.BufferUsageMapRead)
	if mapResult.Error != nil {
		logger.Error("Failed to map buffer:", mapResult.Error.Error())
		return
	}

	arrayBuffer := readBuffer.GetMappedRange(0, 4)
	data := js.Global().Get("Float32Array").New(arrayBuffer)
	result := data.Index(0).Float()

	logger.Log("Compute shader result:", result, "(5.0 + 7.0 = 12.0)")
	readBuffer.Unmap()
}

func main() {
	logger := core.NewLogger()

	// Get canvas element
	canvas := js.Global().Get("document").Call("getElementById", "canvas")

	// Initialize WebGPU context
	gpu := core.NewGPU()
	if gpu == nil {
		logger.Error("WebGPU not supported")
		return
	}

	// Request adapter
	adapterResult := <-gpu.RequestAdapter()
	if adapterResult.Error != nil {
		logger.Error("Failed to request adapter:", adapterResult.Error.Error())
		return
	}
	adapter := adapterResult.Adapter

	// Request device
	deviceResult := <-adapter.RequestDevice()
	if deviceResult.Error != nil {
		logger.Error("Failed to request device:", deviceResult.Error.Error())
		return
	}
	device := deviceResult.Device

	// Get WebGPU context from canvas
	context := core.NewContext(canvas)

	// Configure the context
	format := gpu.GetPreferredCanvasFormat()
	config := core.ContextConfig{
		Device: device,
		Format: format,
	}
	context.Configure(config)

	logger.Log("WebGPU initialized successfully")

	// Load shader code embedded at compile time
	shaderDesc := descriptors.ShaderDescriptor{
		Code: shaderCode,
	}
	shaderModule := device.CreateShaderModule(&shaderDesc)

	// Create render pipeline
	pipelineDesc := descriptors.PipelineDescriptor{
		Vertex: descriptors.VertexState{
			Module:     shaderModule,
			EntryPoint: "vertexMain",
		},
		Fragment: descriptors.FragmentState{
			Module:     shaderModule,
			EntryPoint: "fragmentMain",
			Targets: []descriptors.ColorTargetState{
				{Format: format},
			},
		},
		Layout: "auto",
		Primitive: descriptors.PrimitiveState{
			Topology: "triangle-list",
		},
	}

	pipeline := device.CreateRenderPipeline(&pipelineDesc)

	// Render function
	var renderLoop js.Func
	renderLoop = js.FuncOf(func(this js.Value, args []js.Value) any {
		commandEncoder := device.CreateCommandEncoder()

		textureView := context.GetCurrentTexture().CreateView()

		renderPassDesc := descriptors.RenderPassDescriptor{
			ColorAttachments: []descriptors.ColorAttachment{
				{
					View: textureView,
					ClearValue: descriptors.ClearValue{
						R: 0.0,
						G: 0.0,
						B: 0.0,
						A: 1.0,
					},
					LoadOp:  "clear",
					StoreOp: "store",
				},
			},
		}

		passEncoder := commandEncoder.BeginRenderPass(renderPassDesc)
		passEncoder.SetPipeline(pipeline)
		passEncoder.Draw(3, 1, 0, 0)
		passEncoder.End()

		commandBuffer := commandEncoder.Finish()
		device.Queue().Submit(commandBuffer)

		js.Global().Call("requestAnimationFrame", renderLoop)
		return nil
	})

	// Start the render loop
	js.Global().Call("requestAnimationFrame", renderLoop)

	// Run compute shader example
	runComputeShader(device, logger)

	logger.Log("Triangle rendered")

	// Keep the program running
	select {}
}
