import { useState } from "react";
import type { NewRepository } from "../../components/repository/RepositoryPicker.tsx";
import { existing, type Reachable } from "../../components/repository/search.ts";
import { repoTitle, slugOf } from "../../lib/repos.ts";

/** New Project's name and repository, which fill each other in: a repository names the project until you name it
 * yourself, and a new repository is named after the project until you name that. */
export function useRepositoryChoice(reach: Reachable | undefined) {
  const [name, setName] = useState("");
  // The name a chosen repository filled in.
  const [filled, setFilled] = useState("");
  const [repo, setRepo] = useState("");
  const [making, setMaking] = useState(false);
  const [org, setOrg] = useState("");
  // The new repository's own name; none while it follows the project's.
  const [typed, setTyped] = useState<string>();
  const fill = (title: string) => {
    if (name !== filled) return;
    setName(title);
    setFilled(title);
  };
  const owner = org || reach?.owners[0] || "";
  const newName = typed ?? slugOf(name);
  const made = owner && slugOf(newName) ? `${owner}/${slugOf(newName)}` : "";
  const fresh: NewRepository = {
    owner,
    name: newName,
    chosen: making,
    onChange: (next) => {
      if (next.owner !== undefined) setOrg(next.owner);
      if (next.name === undefined) return;
      setTyped(next.name);
      fill(repoTitle(slugOf(next.name)));
    },
    onMake: (where, wanted) => {
      setOrg(where);
      setMaking(true);
      setRepo("");
      setTyped(wanted || undefined);
      fill(repoTitle(wanted));
    },
  };
  return {
    name,
    setName,
    /** The one chosen from the list, "" when a new one is made. */
    repo,
    onRepo: (next: string) => {
      setRepo(next);
      setMaking(false);
      fill(repoTitle(next));
    },
    fresh,
    /** What project.create is sent: the chosen one, or the new one's full name. */
    repository: making ? made : repo,
    /** The new one's name is one the App already reaches. */
    clash: making && !!made && !!reach && existing(reach, made),
  };
}
