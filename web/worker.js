// Runs one Go program, its name is the name of the worker.
importScripts("exec.js")
self.nzWasm = {}
const ready = new Promise((ok, no) => {
  self.nzWasmReady = ok
  const go = new Go()
  WebAssembly.instantiateStreaming(fetch(self.name + ".wasm"), go.importObject).then(({ instance }) => go.run(instance))
    .then(() => { throw new Error("the program ended") }).catch((error) => { no(error); postMessage({ dead: error.message }) })
})
ready.catch(() => {})

onmessage = async ({ data: { id, name, value, file } }) => {
  try {
    await ready
    if (!Object.hasOwn(nzWasm, name)) throw new Error("no function " + name)
    const bytes = file instanceof Blob ? new Uint8Array(await file.arrayBuffer()) : file
    postMessage({ id, out: JSON.parse(await nzWasm[name](JSON.stringify(value ?? null), bytes)) })
  } catch (error) { postMessage({ id, error: error.message }) }
}
