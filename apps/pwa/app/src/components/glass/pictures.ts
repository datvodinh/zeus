const files = import.meta.glob<string>("../../assets/glass/**/*.webp", {
  eager: true,
  query: "?url",
  import: "default",
});

export interface Picture {
  image: ImageBitmap | HTMLImageElement | null;
  waiting: (() => void)[];
}
export interface Wanted {
  hat: string;
  color: string;
  item: string;
  theme: "dark" | "light";
  asleep: boolean;
  small: boolean;
}

const kept = new Map<string, Picture>();

const url = (
  part: "body" | "look" | "item",
  name: string,
  { theme, small }: Pick<Wanted, "theme" | "small">,
) => files[`../../assets/glass/${part}/${name}-${theme}${small ? "-s" : ""}.webp`] ?? "";

export const bodyUrl = (w: Wanted, pose: "ready" | "sleep") =>
  url("body", `${w.color || "clear"}-${pose}`, w);
export const hatUrl = (w: Wanted) => (w.hat && w.hat !== "classic" ? url("look", w.hat, w) : "");
export const itemUrl = (w: Pick<Wanted, "item" | "theme" | "small">) =>
  w.item ? url("item", w.item, w) : "";

async function unpack(src: string): Promise<ImageBitmap | HTMLImageElement> {
  if (typeof createImageBitmap === "function") {
    try {
      const answer = await fetch(src);
      if (answer.ok) return await createImageBitmap(await answer.blob());
    } catch {
      return element(src);
    }
  }
  return element(src);
}

function element(src: string): Promise<HTMLImageElement> {
  return new Promise((ready, failed) => {
    const image = new Image();
    image.addEventListener("load", () => ready(image));
    image.addEventListener("error", failed);
    image.src = src;
  });
}

export function picture(src: string, then?: () => void): Picture | null {
  if (!src) return null;
  let entry = kept.get(src);
  if (!entry) {
    const fresh: Picture = { image: null, waiting: [] };
    kept.set(src, fresh);
    entry = fresh;
    void unpack(src).then(
      (image) => {
        fresh.image = image;
        for (const f of fresh.waiting.splice(0)) f();
      },
      () => kept.delete(src),
    );
  }
  if (!entry.image && then) entry.waiting.push(then);
  return entry;
}
