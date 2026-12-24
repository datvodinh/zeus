import { useState } from "react";
import type { NewRepository } from "../../components/repository/RepositoryPicker.tsx";
import { existing, type Reachable } from "../../components/repository/search.ts";
import { repoTitle, slugOf } from "../../lib/repos.ts";

export function useRepositoryChoice(reach: Reachable | undefined) {
  const [name, setName] = useState("");
  const [filled, setFilled] = useState("");
  const [repo, setRepo] = useState("");
  const [org, setOrg] = useState("");
  const [typed, setTyped] = useState<string>();
  const fill = (title: string) => {
    if (name !== filled) return;
    setName(title);
    setFilled(title);
  };
  const owner = org || reach?.owners[0] || "";
  const slug = typed ?? slugOf(name);
  const made = owner && slug ? `${owner}/${slug}` : "";
  const fresh: NewRepository = {
    owner,
    name: slug,
    chosen: !repo,
    onMake: (next) => {
      setRepo("");
      setOrg(next.owner);
      setTyped(next.name === slugOf(name) ? undefined : next.name);
      fill(repoTitle(next.name));
    },
  };
  return {
    name,
    setName,
    repo,
    onRepo: (next: string) => {
      setRepo(next);
      fill(repoTitle(next));
    },
    fresh,
    repository: repo || made,
    clash: !repo && !!made && !!reach && existing(reach, made),
  };
}
