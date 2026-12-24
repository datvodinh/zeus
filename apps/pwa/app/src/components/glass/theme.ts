const listening = new Set<() => void>();
let watch: MutationObserver | null = null;

export const themeAt = (el: Element): "dark" | "light" =>
  el.closest<HTMLElement>("[data-theme]")?.dataset.theme === "light" ? "light" : "dark";

export function onTheme(changed: () => void): () => void {
  listening.add(changed);
  if (!watch) {
    watch = new MutationObserver(() => {
      for (const f of listening) f();
    });
    watch.observe(document.documentElement, { attributes: true, attributeFilter: ["data-theme"] });
  }
  return () => {
    listening.delete(changed);
    if (listening.size > 0) return;
    watch?.disconnect();
    watch = null;
  };
}
