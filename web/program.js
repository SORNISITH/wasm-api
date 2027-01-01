// The functions of one Go program: import calc from "/wasm/calc.js"; await calc.add([1, 2])
// The program loads at the first call and runs in a worker, so the page never waits for it.
const program = new URL(import.meta.url).pathname.split("/").pop().replace(/\.js$/, "")
const calls = new Map()
let worker, last = 0

const end = (message) => {
  worker?.terminate()
  worker = undefined
  for (const call of calls.values()) call.no(new Error(message))
  calls.clear()
}

const start = () => {
  worker = new Worker(new URL("worker.js", import.meta.url), { name: program })
  worker.onerror = (event) => end(event.message || "the program could not start")
  worker.onmessage = ({ data }) => {
    if (data.dead) return end(data.dead) // the next call starts it again
    const call = calls.get(data.id)
    calls.delete(data.id)
    if (data.error === undefined) call.ok(data.out); else call.no(new Error(data.error))
  }
}

// stop: ends the program in the middle of its work.
export const stop = () => end("stopped")

export default new Proxy({}, {
  get: (_, name) => typeof name != "string" || name == "then" ? undefined : (value, file) => new Promise((ok, no) => {
    if (!worker) start()
    worker.postMessage({ id: ++last, name, value, file })
    calls.set(last, { ok, no })
  }),
})
