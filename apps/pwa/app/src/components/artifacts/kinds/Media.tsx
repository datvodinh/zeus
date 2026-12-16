import type { MediaItemVm } from "@app/client";
import { fileURL } from "../words.ts";
import type { Version } from "./useBody.ts";

/** One picture, video or sound of a media artifact, from the version's own files. */
export function MediaView({ item, v, still = false }: { item: MediaItemVm; v: Version; still?: boolean }) {
  const src = fileURL(v.project, v.name, v.version, item.file);
  // oxlint-disable-next-line jsx-a11y/media-has-caption -- an agent's video comes with no captions file; the caption under it names it
  const video = <video src={src} controls preload="metadata" />;
  // oxlint-disable-next-line jsx-a11y/media-has-caption -- the same for a sound
  const sound = <audio src={src} controls={!still} preload="none" />;
  return (
    <figure className="kmedia" data-testid="media-item">
      {item.media === "video" ? (
        still ? (
          <video src={src} preload="metadata" muted />
        ) : (
          video
        )
      ) : item.media === "sound" ? (
        sound
      ) : (
        <img src={src} alt={item.caption || item.label} loading="lazy" />
      )}
      {item.caption && <figcaption>{item.caption}</figcaption>}
    </figure>
  );
}
