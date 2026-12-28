import { KindIcon, type KindName } from "@app/ui";
import { Cut } from "./Cut.tsx";

interface FileBoxProps {
  icon: KindName;
  name: string;
  /** A file's name is cut in its middle, so its ending stays. */
  file?: boolean;
  line?: string;
  /** An address outside the app. What is in it opens with `onClick`. */
  href?: string;
  disabled?: boolean;
  onClick?: () => void;
  testId: string;
  state?: string;
}

/** What is attached to a message, in a box as wide as its words. */
export function FileBox({ icon, name, file, line, href, disabled, onClick, testId, state }: FileBoxProps) {
  const words = (
    <>
      <KindIcon name={icon} />
      <span className="w">
        <span className="nm">{file ? <Cut words={name} /> : <span className="one">{name}</span>}</span>
        {line && <span className="ln one num">{line}</span>}
      </span>
    </>
  );
  if (href)
    return (
      <a className="fbox press" href={href} target="_blank" rel="noreferrer" data-testid={testId}>
        {words}
      </a>
    );
  if (!onClick)
    return (
      <div className="fbox" data-testid={testId}>
        {words}
      </div>
    );
  return (
    <button
      type="button"
      className="fbox press"
      disabled={disabled}
      onClick={onClick}
      data-testid={testId}
      data-state={state}
    >
      {words}
    </button>
  );
}
