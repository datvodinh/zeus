import { Sheet } from "@app/ui";
import { harnessName } from "../../lib/names.ts";
import { Command } from "../form/Command.tsx";

const commands: Record<string, string> = {
  "claude-code": "claude",
  codex: "codex login",
  opencode: "opencode auth login",
  "grok-build": "grok login",
};

const keys: Record<string, string> = {
  "gemini-cli": "GEMINI_API_KEY",
  "computer-use": "ANTHROPIC_API_KEY",
};

export const signsIn = (harness: string) => harness in commands || harness in keys;

export function SignInSheet({
  harness,
  machine,
  onClose,
}: {
  harness: string;
  machine: string;
  onClose: () => void;
}) {
  const command = commands[harness];
  const words = command ? `Run this on ${machine}.` : `Set this where the daemon of ${machine} runs.`;
  return (
    <Sheet title={harnessName[harness] ?? harness} onClose={onClose} width={420} testId="sign-in-sheet">
      <p className="lead t-sub t2">{words} It shows here within a minute.</p>
      <Command text={command ?? `${keys[harness]}=`} copy testId="sign-in-command" />
    </Sheet>
  );
}
