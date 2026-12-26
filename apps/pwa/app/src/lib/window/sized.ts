export function sized(el: Element, fit: () => void): () => void {
  fit();
  if (typeof ResizeObserver === "undefined") return () => {};
  const watch = new ResizeObserver(fit);
  watch.observe(el);
  return () => watch.disconnect();
}
