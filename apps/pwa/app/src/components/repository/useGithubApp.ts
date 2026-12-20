import { type GithubAppStatus, githubApp } from "@app/client";
import { useEffect, useState } from "react";

/** The broker's App as its owner sees it: "other" is anyone the broker refuses it to, who only read the words. */
export type GithubAppView = { who: "loading" } | { who: "other" } | { who: "owner"; status: GithubAppStatus };

export function useGithubApp(): GithubAppView {
  const [view, setView] = useState<GithubAppView>({ who: "loading" });
  useEffect(() => {
    let live = true;
    githubApp.status().then(
      (status) => live && setView({ who: "owner", status }),
      () => live && setView({ who: "other" }),
    );
    return () => {
      live = false;
    };
  }, []);
  return view;
}
