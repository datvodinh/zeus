import { Command } from "../../components/form/Command.tsx";
import { Intro } from "./Intro.tsx";

export function NoOwnerScreen({ error }: { error: string }) {
  return (
    <Intro
      testId="no-owner"
      mood="hello"
      title="No owner yet"
      words="Whoever runs this broker claims it with its setup link. On the server, this prints the link again."
      error={error}
      foot={<Command text="mise run setup-link" copy testId="setup-link-command" />}
    />
  );
}
