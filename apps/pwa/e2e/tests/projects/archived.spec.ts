import { expect, test, virtualPasskey } from "../../support/stack.ts";

type Listed = { projects: { projects?: { id: string }[] } };

// Archived projects (contract 18): the sidebar ends with Archived and its count; the list unarchives a project, and
// deletes one for good after the passkey. Every open page of a deleted project closes with the toast.
test("Archived counts the archived projects, Unarchive brings one back, and Delete asks for the passkey and the project is gone", async ({
  page,
  context,
  newBroker,
}) => {
  const app = page;
  const broker = await newBroker();
  await virtualPasskey(app);
  await app.goto(`${broker.url}/#setup=${broker.setupToken}`);
  await app.getByTestId("welcome").getByRole("button", { name: "Create a Passkey" }).click();
  await app.getByTestId("codes-continue").click();
  await broker.adopt(context);
  await broker.project("Billing web");
  const kept = await broker.project("Old landing");
  const gone = await broker.project("Test project");
  for (const id of [kept, gone]) await broker.do({ projectFlags: { id, archived: true } });

  await app.goto(broker.url);
  const side = app.getByTestId("side-projects");
  await expect(side.getByTestId("side-archived")).toContainText("2");
  await side.getByTestId("side-archived").click();
  await expect(app).toHaveURL(/\/archived$/);
  const rows = app.getByTestId("archived-row");
  await expect(rows).toHaveCount(2);

  await rows.filter({ hasText: "Old landing" }).click({ button: "right" });
  await app.getByTestId("hold-unarchive-project").click();
  await expect(rows).toHaveCount(1);
  await expect(side.getByTestId("project-row").filter({ hasText: "Old landing" })).toBeVisible();
  await expect(side.getByTestId("side-archived")).toContainText("1");

  // A second window shows the project that is about to go; it closes to Projects when it is deleted.
  const other = await context.newPage();
  await other.goto(`${broker.url}/p/${gone}`);
  await expect(other.getByRole("textbox", { name: "Message" })).toBeVisible();

  await rows.filter({ hasText: "Test project" }).click({ button: "right" });
  await app.getByTestId("hold-delete-project").click();
  const sheet = app.getByTestId("delete-sheet");
  await expect(app.getByRole("dialog", { name: "Delete Test project?" })).toBeVisible();
  await expect(sheet).toContainText("Its chat, threads, files, schedules and memory go");
  await expect(sheet).toContainText("on GitHub is not touched.");
  const stepped = app.waitForResponse((r) => r.url().endsWith("/v1/auth/stepup/finish") && r.ok());
  await sheet.getByTestId("delete-confirm").click();
  await stepped;
  await expect(sheet).toHaveCount(0);
  await expect(rows).toHaveCount(0);
  await expect(app.getByText("Test project was deleted")).toBeVisible();
  await expect(side.getByTestId("side-archived")).toHaveCount(0);
  await expect(other).not.toHaveURL(new RegExp(`/p/${gone}`));
  await expect(other.getByText("Test project was deleted")).toBeVisible();

  const archived = await broker.do<Listed>({ projectList: { archived: true } });
  const active = await broker.do<Listed>({ projectList: {} });
  const all = [...(archived.projects.projects ?? []), ...(active.projects.projects ?? [])];
  expect(all.map((p) => p.id)).not.toContain(gone);
});
