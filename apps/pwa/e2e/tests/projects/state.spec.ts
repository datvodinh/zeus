import { expect, test } from "../../support/stack.ts";

type Projects = { projects: { projects: { id: string; name: string; env: string }[] } };

// A project's state is committed to its repository. While GitHub cannot be reached a change waits, and the page that
// says where the project runs counts what waits; once GitHub is back they are pushed and the row goes.
test("the project shows state not pushed yet", async ({ page: app, context, newBroker }) => {
  // The state writer asks GitHub again as often as a pull request is asked about.
  const broker = await newBroker({ args: ["-pull-poll", "1s"] });
  await broker.signIn(context);
  const p = await broker.project("Storefront");
  await app.goto(`${broker.url}/p/${p}/settings/machines`);
  await expect(app.getByTestId("project-access")).toContainText("Runs this project");
  await expect(app.getByTestId("state-unpushed")).toHaveCount(0);

  await broker.githubAway(true);
  const list = await broker.do<Projects>({ projectList: {} });
  const row = list.projects.projects.find((x) => x.id === p);
  await broker.do({
    projectUpdate: { id: p, name: row?.name, env: row?.env, instructions: "Ship on Fridays." },
  });
  const waiting = app.getByTestId("state-unpushed");
  await expect(waiting).toContainText("Not pushed yet");
  // The project's own files may wait beside the instructions, so the count is at least one.
  await expect(waiting).toContainText(/[1-9]\d* changes?/);

  await broker.githubAway(false);
  const unpushed = async () =>
    (
      await broker.do<{ projects: { projects: { id: string; stateUnpushed?: number }[] } }>({
        projectList: {},
      })
    ).projects.projects.find((x) => x.id === p)?.stateUnpushed ?? 0;
  await expect.poll(unpushed, { timeout: 20000 }).toBe(0);
  await expect(waiting).toHaveCount(0);
});
