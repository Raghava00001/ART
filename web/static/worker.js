// ART Studio — WebAssembly engine worker
//
// Each Web Worker runs its own copy of the Go engine. The page runs several of
// these in parallel (one per spare CPU core) and coordinates them:
//   init   → every copy loads the same image/settings with a different seed
//   search → every copy proposes its best next shape
//   apply  → the page sends the winning shape to every copy, keeping them identical
//
// Protocol: the page posts { id, action, ...args }, the worker replies
// { id, ok: true, result } or { id, ok: false, error }.
importScripts('wasm_exec.js');

let ready = null;

function boot(module) {
  if (ready) return ready;
  ready = (async () => {
    const go = new Go();
    let instance;
    if (module) {
      instance = await WebAssembly.instantiate(module, go.importObject);
    } else {
      // same version tag as this worker's own URL (worker.js?v=...)
      const res = await fetch('primitive.wasm' + self.location.search);
      const bytes = await res.arrayBuffer();
      ({ instance } = await WebAssembly.instantiate(bytes, go.importObject));
    }
    go.run(instance); // registers the primitive* functions on self
    if (typeof self.primitiveSearch !== 'function') {
      throw new Error('WebAssembly engine did not register its functions');
    }
  })();
  return ready;
}

function unwrap(res) {
  if (res && res.error) throw new Error(res.error);
  return res;
}

const handlers = {
  async boot({ module }) {
    await boot(module);
    return { ready: true };
  },

  async init(p) {
    await boot();
    return unwrap(self.primitiveInit(
      p.imageData,
      p.mode ?? 1,
      p.count || 100,
      p.alpha ?? 128,
      p.repeat ?? 1,
      p.resolution || 256,
      p.pyramid !== false,
      p.palette || '',
      p.seed || 0,
      p.maskData || ''
    ));
  },

  async extend({ count, maskData }) {
    return unwrap(self.primitiveExtend(count || 50, maskData || ''));
  },

  async search({ share }) {
    return unwrap(self.primitiveSearch(share || 1));
  },

  async apply({ shape, alpha, nps }) {
    return unwrap(self.primitiveApply(shape, alpha, nps || 0));
  },

  async finish() {
    return unwrap(self.primitiveFinish());
  },

  async stop() {
    if (typeof self.primitiveStop === 'function') self.primitiveStop();
    return true;
  },
};

self.onmessage = async (e) => {
  const { id, action, ...args } = e.data || {};
  const handler = handlers[action];
  if (!handler) {
    postMessage({ id, ok: false, error: `unknown action ${action}` });
    return;
  }
  try {
    const result = await handler(args);
    postMessage({ id, ok: true, result });
  } catch (err) {
    postMessage({ id, ok: false, error: err && err.message ? err.message : String(err) });
  }
};
