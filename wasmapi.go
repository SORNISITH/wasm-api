// Package wasmapi:
//
//	wasm := wasmapi.New(wasmapi.Config{Router: r, Files: os.DirFS("web/wasm")})
//	err := wasm.Init() // in the page: import calc from "/wasm/calc.js"; await calc.add([1, 2])
//
// Build: go run github.com/SORNISITH/wasm-api/cmd/wasm ./calc ./web/wasm
// Routes: GET /wasm/NAME.js  /wasm/NAME.wasm  /wasm/worker.js  /wasm/exec.js
package wasmapi

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

//go:embed web
var web embed.FS

// Config [Public]: settings and dependencies.
type Config struct {
	Router gin.IRouter // r, or nil -> no routes
	Files  fs.FS       // os.DirFS("web/wasm") or an embed.FS, required: NAME.wasm and exec.js from cmd/wasm
	Prefix string      // "/wasm" (default)
}

// file [Private]: one answer, ready to send.
type file struct {
	kind, tag  string
	full, tiny []byte // tiny: with gzip
}

// Module [Public]: brings Go programs to the browser.
type Module struct {
	config Config
	files  map[string]file
}

var programName = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

// New [Public]: creates the module.
func New(config Config) *Module {
	if config.Prefix == "" {
		config.Prefix = "/wasm"
	}
	return &Module{config: config, files: map[string]file{}}
}

// Init [Public]: reads the programs and mounts the routes.
func (m *Module) Init() error {
	if m.config.Files == nil {
		return errors.New("wasm-api: Files is required")
	}
	programs, err := fs.Glob(m.config.Files, "*.wasm")
	if err != nil {
		return fmt.Errorf("wasm-api: %w", err)
	}
	if len(programs) == 0 {
		return errors.New("wasm-api: no NAME.wasm in Files, build one with cmd/wasm")
	}
	if err := errors.Join(m.add(m.config.Files, "exec.js", "exec.js"), m.add(web, "web/worker.js", "worker.js")); err != nil {
		return err
	}
	for _, program := range programs {
		name := strings.TrimSuffix(program, ".wasm")
		if !programName.MatchString(name) || name == "worker" || name == "exec" {
			return fmt.Errorf("wasm-api: %s: use another name, small letters, 0-9, - and _", program)
		}
		if err := errors.Join(m.add(m.config.Files, program, program), m.add(web, "web/program.js", name+".js")); err != nil {
			return err
		}
	}
	if m.config.Router != nil {
		m.config.Router.GET(m.config.Prefix+"/:file", m.handleFile)
	}
	return nil
}

// add [Private]: reads one file and makes it small.
func (m *Module) add(from fs.FS, path, name string) error {
	content, err := fs.ReadFile(from, path)
	if err != nil {
		return fmt.Errorf("wasm-api: %w", err)
	}
	var tiny bytes.Buffer
	w, _ := gzip.NewWriterLevel(&tiny, gzip.BestCompression)
	_, err = w.Write(content)
	if err := errors.Join(err, w.Close()); err != nil {
		return err
	}
	kind := "text/javascript; charset=utf-8"
	if strings.HasSuffix(name, ".wasm") {
		kind = "application/wasm"
	}
	m.files[name] = file{kind, fmt.Sprintf("%x", sha256.Sum256(content))[:20], content, tiny.Bytes()}
	return nil
}

// handleFile [Route]: GET /wasm/:file
func (m *Module) handleFile(c *gin.Context) {
	f, ok := m.files[c.Param("file")]
	if !ok {
		c.Status(http.StatusNotFound)
		return
	}
	c.Header("Content-Type", f.kind)
	c.Header("Cache-Control", "no-cache") // the browser keeps it and asks if it is still the same
	c.Header("Vary", "Accept-Encoding")
	if c.Param("file") == "worker.js" {
		// Only the worker may start a program, the rules of the page stay as they are.
		c.Header("Content-Security-Policy", "default-src 'none'; script-src 'self' 'wasm-unsafe-eval'; connect-src 'self'")
	}
	body, tag := f.full, f.tag
	if strings.Contains(c.GetHeader("Accept-Encoding"), "gzip") {
		body, tag = f.tiny, f.tag+"-gz"
		c.Header("Content-Encoding", "gzip")
	}
	c.Header("ETag", `"`+tag+`"`)
	http.ServeContent(c.Writer, c.Request, "", time.Time{}, bytes.NewReader(body))
}
