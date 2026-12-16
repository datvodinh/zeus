import { Icon, type IconName, Sheet } from "@app/ui";

const rows: [IconName, string, string][] = [
  [
    "globe",
    "No internet",
    "It loads only its own files from its own host. Nothing typed into it can be sent anywhere.",
  ],
  [
    "lock",
    "Away from your session",
    "It runs on another host with no cookie and no token, so it can’t act as you.",
  ],
  [
    "shield",
    "Checked before it was kept",
    "Every file was checked for secrets and the run’s keys before it was kept.",
  ],
  ["users", "Never a sign-in page", "The app never fills a password or a passkey in it, whatever it shows."],
];

/** What the sandbox of a page an agent made keeps from it. */
export function AboutSheet({ onClose }: { onClose: () => void }) {
  return (
    <Sheet title="Made by an agent" detent="partial" onClose={onClose}>
      <div className="aabout" data-testid="artifact-about">
        {rows.map(([icon, title, text]) => (
          <div key={title} className="aaboutrow">
            <Icon name={icon} size="s" />
            <span>
              <b>{title}</b>
              <small>{text}</small>
            </span>
          </div>
        ))}
      </div>
    </Sheet>
  );
}
