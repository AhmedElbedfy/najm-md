// Turns Markdown into clean HTML with Najm's own Go code (najm.wasm.gz, built
// from internal/online). It runs beside the page, so a long text can't freeze
// it, and the page can stop it.
importScripts("wasm_exec.js");

const ready = (async () => {
  const got = await fetch("najm.wasm.gz");
  if (!got.ok) throw new Error("najm.wasm.gz: " + got.status);
  let bytes = await got.arrayBuffer();
  const top = new Uint8Array(bytes, 0, 2);
  if (top[0] === 0x1f && top[1] === 0x8b) { // still packed: the server didn't unpack it on the way
    bytes = await new Response(new Blob([bytes]).stream().pipeThrough(new DecompressionStream("gzip"))).arrayBuffer();
  }
  const go = new Go();
  const { instance } = await WebAssembly.instantiate(bytes, go.importObject);
  go.run(instance);
  // Everything is loaded, so nothing here needs the network from now on.
  for (const name of ["fetch", "XMLHttpRequest", "WebSocket", "EventSource", "WebTransport", "importScripts"]) self[name] = undefined;
})();

ready.then(() => postMessage({ ready: true }), () => postMessage({ failed: true }));
onmessage = async ({ data }) => {
  await ready;
  let made;
  try { made = najmRender(data.text); } catch { made = null; } // thousands of levels inside each other can end it
  postMessage({ id: data.id, ...(made || { error: "heavy" }) });
};
