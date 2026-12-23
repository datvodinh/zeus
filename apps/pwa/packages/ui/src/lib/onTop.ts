export function onTop(el: HTMLElement | null): boolean {
  const all = document.querySelectorAll(":is(.sheet, .pop, .menu):not(.leaving)");
  return all.length === 0 || all[all.length - 1] === el;
}
