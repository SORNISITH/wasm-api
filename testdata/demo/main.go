//go:build js && wasm

package main

import (
	"errors"
	"os"

	"github.com/SORNISITH/wasm-api/browser"
)

func main() {
	browser.Handle("add", func(numbers []int, _ []byte) (int, error) {
		sum := 0
		for _, n := range numbers {
			sum += n
		}
		return sum, nil
	})
	browser.Handle("size", func(name string, file []byte) (map[string]any, error) {
		return map[string]any{"name": name, "size": len(file), "last": file[len(file)-1]}, nil
	})
	browser.Handle("fail", func(any, []byte) (int, error) { return 0, errors.New("no luck, ខ្មែរ") })
	browser.Handle("exit", func(any, []byte) (int, error) { os.Exit(1); return 0, nil })
	browser.Run()
}
