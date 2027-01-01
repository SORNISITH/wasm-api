package wasmapi

import (
	"compress/gzip"
	"io"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/gin-gonic/gin"
)

func TestFiles(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	program := strings.Repeat("program ", 1000)
	if err := New(Config{Router: r, Files: fstest.MapFS{"calc.wasm": {Data: []byte(program)}, "exec.js": {Data: []byte("exec")}, "secret.txt": {Data: []byte("x")}}}).Init(); err != nil {
		t.Fatal(err)
	}
	get := func(path string, status int, headers ...string) *httptest.ResponseRecorder {
		t.Helper()
		w, q := httptest.NewRecorder(), httptest.NewRequest("GET", path, nil)
		for i := 0; i < len(headers); i += 2 {
			q.Header.Set(headers[i], headers[i+1])
		}
		if r.ServeHTTP(w, q); w.Code != status {
			t.Fatalf("%s: %d, want %d", path, w.Code, status)
		}
		return w
	}
	if w := get("/wasm/calc.wasm", 200); w.Body.String() != program || w.Header().Get("Content-Type") != "application/wasm" {
		t.Error(w.Header())
	}
	small := get("/wasm/calc.wasm", 200, "Accept-Encoding", "gzip, br")
	unzip, err := gzip.NewReader(small.Body)
	if err != nil {
		t.Fatal(err)
	}
	if text, err := io.ReadAll(unzip); err != nil || string(text) != program {
		t.Error("gzip: ", len(text), err)
	}
	get("/wasm/calc.wasm", 304, "Accept-Encoding", "gzip, br", "If-None-Match", small.Header().Get("ETag"))
	get("/wasm/calc.wasm", 200, "If-None-Match", small.Header().Get("ETag"))
	if w := get("/wasm/worker.js", 200); !strings.Contains(w.Header().Get("Content-Security-Policy"), "'wasm-unsafe-eval'") {
		t.Error("the worker may not start a program")
	}
	get("/wasm/calc.js", 200)
	get("/wasm/exec.js", 200)
	get("/wasm/secret.txt", 404)
	get("/wasm/other.js", 404)

	exec := &fstest.MapFile{}
	for name, files := range map[string]fstest.MapFS{"empty": {}, "no exec.js": {"a.wasm": exec}, "taken name": {"worker.wasm": exec, "exec.js": exec}, "wrong name": {"A b.wasm": exec, "exec.js": exec}} {
		if New(Config{Files: files}).Init() == nil {
			t.Error("accepted: ", name)
		}
	}
	if New(Config{}).Init() == nil {
		t.Error("accepted: no Files")
	}
}

func TestProgram(t *testing.T) {
	folder := t.TempDir()
	if out, err := exec.Command("go", "run", "./cmd/wasm", "./testdata/demo", folder).CombinedOutput(); err != nil {
		t.Fatal(string(out), err)
	}
	if err := New(Config{Files: os.DirFS(folder)}).Init(); err != nil {
		t.Fatal(err)
	}
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip(err)
	}
	out, err := exec.Command("node", "testdata/run.js", folder, "web/worker.js").Output()
	want := []string{"1 42", `2 {"last":255,"name":"សួស្តី","size":3}`, "3 no luck, ខ្មែរ", "4 json: cannot unmarshal", "5 panic: ", "6 no function toString", "7 2", "8 ", "dead"}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if err != nil || len(lines) != len(want) {
		t.Fatalf("%s %v", out, err)
	}
	for i, line := range lines {
		if !strings.HasPrefix(line, want[i]) {
			t.Errorf("%q, want %q", line, want[i])
		}
	}
}
