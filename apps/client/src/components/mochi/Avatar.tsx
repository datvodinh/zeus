import { projectAvatarKeys, projectAvatarLooks } from "@app/ui";
import beanie from "../../assets/avatars/mochi-beanie.webp";
import cap from "../../assets/avatars/mochi-cap.webp";
import chef from "../../assets/avatars/mochi-chef.webp";
import classic from "../../assets/avatars/mochi-classic.webp";
import flower from "../../assets/avatars/mochi-flower.webp";
import glasses from "../../assets/avatars/mochi-glasses.webp";
import goggles from "../../assets/avatars/mochi-goggles.webp";
import hardHat from "../../assets/avatars/mochi-hard-hat.webp";
import headphones from "../../assets/avatars/mochi-headphones.webp";
import partyHat from "../../assets/avatars/mochi-party-hat.webp";
import scarf from "../../assets/avatars/mochi-scarf.webp";
import shades from "../../assets/avatars/mochi-shades.webp";

const art: Record<string, string> = {
  beanie,
  cap,
  chef,
  classic,
  flower,
  glasses,
  goggles,
  "hard-hat": hardHat,
  headphones,
  "party-hat": partyHat,
  scarf,
  shades,
};

const looks = Object.keys(projectAvatarLooks);

function hash(id: string): number {
  let h = 0x811c9dc5;
  for (const b of new TextEncoder().encode(id)) {
    h ^= b;
    h = Math.imul(h, 0x01000193) >>> 0;
  }
  return h;
}

/** A project's Mochi as <look>-<tone>: its own key, or the one its id hashes to (as `ProjectLook.avatar` does). */
export function avatarOf(id: string, avatar = ""): { look: string; tone: string } {
  const dash = avatar.lastIndexOf("-");
  if (dash > 0 && (projectAvatarKeys as readonly string[]).includes(avatar))
    return { look: avatar.slice(0, dash), tone: avatar.slice(dash + 1) };
  const i = hash(id) % (looks.length * 3);
  return { look: looks[i % looks.length] ?? "classic", tone: String(Math.floor(i / looks.length) + 1) };
}

/** The bust of one look on its tone's circle (design system 31). */
export function MochiBust({ look, tone, size }: { look: string; tone: string; size: number }) {
  return (
    <span className={`avatar tone-${tone}`} style={{ width: size, height: size }} aria-hidden>
      <img src={art[look] ?? classic} alt="" />
    </span>
  );
}

/** A project's Mochi, static at every size. */
export function MochiAvatar({ id, avatar, size }: { id: string; avatar?: string; size: number }) {
  const a = avatarOf(id, avatar);
  return <MochiBust look={a.look} tone={a.tone} size={size} />;
}
