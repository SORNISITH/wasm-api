//go:build js && wasm

// Package browser:
//
//	browser.Handle("add", func(numbers []int, _ []byte) (int, error) { return numbers[0] + numbers[1], nil })
//	browser.Run()
package browser

import (
	"encoding/json"
	"fmt"
	"syscall/js"
)

// Handle [Public]: gives a function to the page; file is the second value of the call, a File or Uint8Array, or nil.
func Handle[In, Out any](name string, fn func(in In, file []byte) (Out, error)) {
	js.Global().Get("nzWasm").Set(name, js.FuncOf(func(_ js.Value, args []js.Value) any {
		text, file := args[0].String(), []byte(nil)
		if args[1].Truthy() {
			file = make([]byte, args[1].Get("length").Int())
			js.CopyBytesToGo(file, args[1])
		}
		var answer js.Func
		answer = js.FuncOf(func(_ js.Value, promise []js.Value) any {
			go func() { // the function may wait, for example for the server
				defer answer.Release()
				out, err := call(fn, text, file)
				if err != nil {
					promise[1].Invoke(js.Global().Get("Error").New(err.Error()))
					return
				}
				promise[0].Invoke(out)
			}()
			return nil
		})
		return js.Global().Get("Promise").New(answer)
	}))
}

// call [Private]: runs a function with JSON, a panic becomes an error.
func call[In, Out any](fn func(In, []byte) (Out, error), text string, file []byte) (out string, err error) {
	defer func() {
		if problem := recover(); problem != nil {
			err = fmt.Errorf("panic: %v", problem)
		}
	}()
	var in In
	if err := json.Unmarshal([]byte(text), &in); err != nil {
		return "", err
	}
	result, err := fn(in, file)
	if err != nil {
		return "", err
	}
	content, err := json.Marshal(result)
	return string(content), err
}

// Run [Public]: waits for calls, the last line of main.
func Run() {
	js.Global().Call("nzWasmReady")
	select {}
}
