// Command wasm: go run github.com/SORNISITH/wasm-api/cmd/wasm ./calc ./web/wasm
// Writes: web/wasm/calc.wasm  web/wasm/exec.js
package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	log.SetFlags(0)
	if len(os.Args) != 3 {
		log.Fatal("usage: wasm PACKAGE FOLDER")
	}
	if err := build(os.Args[1], os.Args[2]); err != nil {
		log.Fatal(err)
	}
}

// build [Private]: compiles a package and copies the script of the same Go version.
func build(source, folder string) error {
	path, err := filepath.Abs(source)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return err
	}
	target := filepath.Join(folder, filepath.Base(path)+".wasm")
	cmd := exec.Command("go", "build", "-trimpath", "-ldflags=-s -w", "-o", target, source)
	cmd.Env, cmd.Stdout, cmd.Stderr = append(os.Environ(), "GOOS=js", "GOARCH=wasm"), os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("build %s: %w", source, err)
	}
	root, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return err
	}
	script, err := os.ReadFile(filepath.Join(strings.TrimSpace(string(root)), "lib", "wasm", "wasm_exec.js"))
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(folder, "exec.js"), script, 0o644); err != nil {
		return err
	}
	info, err := os.Stat(target)
	if err == nil {
		fmt.Printf("%s %.1f MB\n", target, float64(info.Size())/(1<<20))
	}
	return err
}
