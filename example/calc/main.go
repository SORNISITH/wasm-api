//go:build js && wasm

// Command calc: the program of the demo, it runs in the browser.
package main

import (
	"crypto/sha256"
	"fmt"
	"math/big"

	"github.com/SORNISITH/wasm-api/browser"
)

func main() {
	browser.Handle("prime", func(number string, _ []byte) (bool, error) {
		n, ok := new(big.Int).SetString(number, 10)
		if !ok || len(number) > 1000 {
			return false, fmt.Errorf("%q is not a number", number)
		}
		return n.ProbablyPrime(20), nil
	})
	browser.Handle("hash", func(_ any, file []byte) (string, error) { return fmt.Sprintf("%x", sha256.Sum256(file)), nil })
	browser.Run()
}
