//go:build js && wasm
// +build js,wasm

package core

import "syscall/js"

type Logger struct {
	console js.Value
}

func NewLogger() *Logger {
	return &Logger{console: js.Global().Get("console")}
}

func (l *Logger) Log(args ...any) {
	l.console.Call("log", args...)
}

func (l *Logger) Error(args ...any) {
	l.console.Call("error", args...)
}

func (l *Logger) Warn(args ...any) {
	l.console.Call("warn", args...)
}

func (l *Logger) Info(args ...any) {
	l.console.Call("info", args...)
}
