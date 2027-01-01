// Runs web/worker.js in node with a small browser around it: node run.js FOLDER WORKER
const fs = require("fs"), vm = require("vm"), [, , folder, worker] = process.argv
Object.assign(globalThis, {
  self: globalThis, name: "demo", importScripts: (file) => vm.runInThisContext(fs.readFileSync(folder + "/" + file, "utf8")),
  fetch: async (file) => new Response(fs.readFileSync(folder + "/" + file), { headers: { "Content-Type": "application/wasm" } }),
  postMessage: (data) => { if (data.dead) console.log("dead"); else console.log(data.id, data.error ?? JSON.stringify(data.out)) },
})
vm.runInThisContext(fs.readFileSync(worker, "utf8"))
const send = (id, name, value, file) => onmessage({ data: { id, name, value, file } })
;(async () => {
  await send(1, "add", [1, 2, 39])
  await send(2, "size", "សួស្តី", new Blob([new Uint8Array([1, 2, 255])]))
  await send(3, "fail")
  await send(4, "add", "text")
  await send(5, "size", "empty")
  await send(6, "toString")
  await send(7, "add", [1, 1])
  send(8, "exit")
})()
