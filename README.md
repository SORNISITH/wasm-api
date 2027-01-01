# wasm-api: Your Go functions in the browser

**[Example](https://sornisith.github.io/example/wasm-api)**

A page calls Go functions like normal JavaScript. The program loads at the first call and runs beside the page, so the page stays fast. Use it to check files or calculate without a server.

## Configuration

`calc/main.go`, the program for the browser:

```go
//go:build js && wasm

package main

import "github.com/SORNISITH/wasm-api/browser"

func main() {
	browser.Handle("add", func(numbers []int, _ []byte) (int, error) { return numbers[0] + numbers[1], nil })
	browser.Handle("size", func(_ any, file []byte) (int, error) { return len(file), nil })
	browser.Run()
}
```

Build it after every change, and after a new Go version:

```bash
go run github.com/SORNISITH/wasm-api/cmd/wasm ./calc ./web/wasm # calc.wasm, exec.js
```

The server:

```go
//go:embed web/wasm
var programs embed.FS

files, _ := fs.Sub(programs, "web/wasm")
err := wasmapi.New(wasmapi.Config{Router: r, Files: files}).Init()
```

The page:

```html
<script type="module">
import calc from "/wasm/calc.js"
const sum = await calc.add([1, 2])
const size = await calc.size(null, input.files[0])
</script>
```

### Config

| Field | Type | Default |
| --- | --- | --- |
| `Files` | `fs.FS` | required; the folder from `cmd/wasm` |
| `Router` | `gin.IRouter` | none = no routes |
| `Prefix` | `string` | `"/wasm"` |

## Custom

```js
import calc, { stop } from "/wasm/calc.js"
button.onclick = stop // ends the work, open calls fail with "stopped"; the next call starts again
```

## API

- `wasmapi.New(config Config) *Module`, `(m *Module) Init() error`
- `browser.Handle(name, func(in In, file []byte) (Out, error))`: `In` and `Out` go as JSON; `file` = second value of the call, a `File`, `Blob` or `Uint8Array`
- `browser.Run()`: last line of `main`
- An error or a panic in Go is an `Error` in JavaScript

## Endpoints

| Method | Path | Returns |
| --- | --- | --- |
| `GET` | `/wasm/NAME.js` | functions of the program `NAME` |
| `GET` | `/wasm/NAME.wasm` | the program, with gzip |
| `GET` | `/wasm/worker.js` `/wasm/exec.js` | start the program |

## Limits

- The smallest program is about 1 MB to download, once. A few lines of work: write JavaScript.
- Everybody can read the program: no passwords or keys in it, and the server checks everything again.
- No database, no files of the computer. HTTP only to your own server.
- `guard-api`: no change needed, only the worker may run the program.

## Example

```sh
go run ./example # http://127.0.0.1:8191
```
