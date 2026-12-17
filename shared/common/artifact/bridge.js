// A page's way to its data through the app that shows it (docs/product/artifacts.md, Live pages). The page holds
// no token: the app makes each call with its own session, for this page's rows alone. Outside an app it is null.
(() => {
  const apple = window.webkit?.messageHandlers?.bridge;
  const framed = window.parent && window.parent !== window;
  if (!apple && !framed) {
    window.bridge = null;
    return;
  }
  let next = 1;
  const waiting = new Map();
  let watchers = [];

  const call = (op, args) => {
    if (apple) return apple.postMessage({ op, ...args });
    return new Promise((resolve, reject) => {
      const id = next++;
      waiting.set(id, { resolve, reject });
      window.parent.postMessage({ bridge: 1, id, op, ...args }, "*");
    });
  };
  const row = (r) => ({ key: r.key, value: JSON.parse(r.value), by: r.by, updated: r.updated });
  const list = () => call("list", {}).then((rows) => rows.map(row));
  const changed = () => {
    if (!watchers.length) return;
    list().then((rows) => {
      for (const f of watchers) {
        try {
          f(rows);
        } catch (e) {
          console.error(e);
        }
      }
    });
  };

  window.addEventListener("message", (e) => {
    const d = e.data;
    if (e.source !== window.parent || !d || d.bridge !== 1) return;
    if (d.changed) return changed();
    const w = waiting.get(d.id);
    if (!w) return;
    waiting.delete(d.id);
    if (d.error) w.reject(new Error(d.error));
    else w.resolve(d.result);
  });

  window.bridge = Object.freeze({
    rows: Object.freeze({
      list,
      put: (key, value) => call("put", { key: String(key), value: JSON.stringify(value ?? null) }).then(row),
      remove: (key) => call("remove", { key: String(key) }).then(() => undefined),
      watch: (f) => {
        watchers.push(f);
        list().then(f);
        return () => {
          watchers = watchers.filter((x) => x !== f);
        };
      },
    }),
  });
  Object.defineProperty(window, "bridgeChanged", { value: changed });
})();
