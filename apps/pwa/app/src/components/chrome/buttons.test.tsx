import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { ArtifactTabs } from "./ArtifactTabs.tsx";

test("ArtifactTabs replaces the address with the project's files or assets page", async () => {
  history.replaceState(null, "", "/p/p1/artifacts/files");
  const before = history.length;
  render(<ArtifactTabs project="p1" on="Files" />);
  expect(screen.getByTestId("artifacts-files").getAttribute("aria-selected")).toBe("true");
  await userEvent.click(screen.getByTestId("artifacts-assets"));
  expect(location.pathname).toBe("/p/p1/artifacts/assets");
  expect(history.length).toBe(before);
});
