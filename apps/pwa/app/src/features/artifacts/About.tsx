import { Sheet } from "@app/ui";

const facts = [
  ["No internet", "It loads only its own files. What you type in it stays in the project."],
  ["Away from your session", "It has no cookie and no key of yours."],
  ["Checked before it was kept", "Every file was checked for secrets."],
  ["Never a sign-in page", "The app never fills a password in it, whatever it shows."],
] as const;

export function AboutSheet({ onClose }: { onClose: () => void }) {
  return (
    <Sheet title="Made by an Agent" onClose={onClose} testId="artifact-about">
      <div className="rows facts">
        {facts.map(([title, text]) => (
          <div key={title}>
            <span className="grow">
              <b className="block">{title}</b>
              <span className="t-sub t2 block">{text}</span>
            </span>
          </div>
        ))}
      </div>
    </Sheet>
  );
}
