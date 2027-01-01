// Demo of wasm-api: go run ./example, then open http://127.0.0.1:8191
package main

import (
	_ "embed"
	"log"
	"net/http"
	"os"
	"os/exec"

	wasmapi "github.com/SORNISITH/wasm-api"
	"github.com/gin-gonic/gin"
)

//go:embed index.html
var page []byte

// check [Private]: stops the demo on a setup error.
func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	folder, err := os.MkdirTemp("", "wasm-api-*")
	check(err)
	// your project: run this once by hand and embed the folder
	build := exec.Command("go", "run", "github.com/SORNISITH/wasm-api/cmd/wasm", "./example/calc", folder)
	build.Stdout, build.Stderr = os.Stdout, os.Stderr
	check(build.Run())

	r := gin.New()
	check(wasmapi.New(wasmapi.Config{Router: r, Files: os.DirFS(folder)}).Init())
	r.GET("/", func(c *gin.Context) { c.Data(http.StatusOK, "text/html; charset=utf-8", page) })
	check(r.Run("127.0.0.1:8191"))
}
