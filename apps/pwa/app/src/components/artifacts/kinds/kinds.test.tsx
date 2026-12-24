import { fireEvent, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, test, vi } from "vitest";
import { bodyVm, chartVm, diagramVm, mediaVm, slideVm, tableVm } from "../../../test/kindsKit.ts";
import { ContextMenuHost } from "../../menu/ContextMenu.tsx";
import { ChartView } from "./Chart.tsx";
import { DiagramView } from "./Diagram.tsx";
import { MediaView } from "./Media.tsx";
import { SlideCard } from "./Slide.tsx";
import { TableView } from "./Table.tsx";
import { anchorsOf } from "./useBody.ts";

const v = { project: "p1", name: "q4", version: 2, kind: "deck", entry: "deck.json", title: "Q4 plan" };

const pinAtOk = (anchor: string) => (anchor === "node:ok" ? <i>1</i> : null);
const titles = (els: Iterable<Element>) => [...els].map((e) => e.querySelector("title")?.textContent);
const height = (el: Element | undefined) => Number(el?.getAttribute("height"));
const top = (el: Element | undefined) => Number(el?.getAttribute("y"));

describe("a chart", () => {
  test("bars stand on the core's ticks, each titled with its label and its value as shown", () => {
    const { container } = render(<ChartView c={chartVm()} />);
    const bars = [...container.querySelectorAll("rect.kchbar")];
    expect(titles(bars)).toEqual(["Q2 · $1.10M", "Q3 · $1.17M", "Q4 · $1.30M"]);
    expect(height(bars[2])).toBeGreaterThan(height(bars[0]));
    expect([...container.querySelectorAll(".ktick")].map((t) => t.textContent)).toEqual([
      "$0",
      "$0.5M",
      "$1M",
      "$1.5M",
    ]);
    expect([...container.querySelectorAll(".kxlabel")].map((t) => t.textContent)).toEqual(["Q2", "Q3", "Q4"]);
    expect(screen.getByRole("img", { name: "Revenue" })).toBeTruthy();
  });

  test("stacked bars sit on one another, and two named series get a legend", () => {
    const c = chartVm({
      stacked: true,
      yMax: 4,
      labels: ["Q1"],
      series: [
        { name: "Team", values: [1], shown: ["$1M"], shade: 1 },
        { name: "Business", values: [2], shown: ["$2M"], shade: 2 },
      ],
    });
    const { container } = render(<ChartView c={c} />);
    const [team, business] = [...container.querySelectorAll("rect.kchbar")];
    expect(top(business) + height(business)).toBeCloseTo(top(team));
    expect([...container.querySelectorAll(".klegend li")].map((l) => l.textContent)).toEqual([
      "Team",
      "Business",
    ]);
  });

  test("a missing value breaks the line, and a value alone is a dot", () => {
    const c = chartVm({
      kind: "line",
      labels: ["Jan", "Feb", "Mar", "Apr"],
      series: [{ name: "", values: [1, null, 1.2, 1.4], shown: ["1", "", "1.2", "1.4"], shade: 1 }],
    });
    const { container } = render(<ChartView c={c} />);
    expect(container.querySelectorAll("polyline.kline")).toHaveLength(2);
    expect(container.querySelectorAll("circle.kdot")).toHaveLength(1);
    expect(container.querySelectorAll("polygon.karea")).toHaveLength(0);
  });

  test("a pie shares the circle by value, and its legend lists each one", () => {
    const c = chartVm({
      kind: "pie",
      labels: ["Starter", "Team", "Business"],
      series: [{ name: "", values: [1, 1, 2], shown: ["25%", "25%", "50%"], shade: 1 }],
    });
    const { container } = render(<ChartView c={c} />);
    expect(titles(container.querySelectorAll("path.kslice"))).toEqual([
      "Starter: 25%",
      "Team: 25%",
      "Business: 50%",
    ]);
    expect([...container.querySelectorAll(".klegend li")].map((l) => l.textContent)).toEqual([
      "Starter25%",
      "Team25%",
      "Business50%",
    ]);
  });
});

describe("a table", () => {
  test("numbers line up at the end, and a long table shows the rest on asking", async () => {
    render(<TableView t={tableVm(5)} rows={3} />);
    const table = screen.getByTestId("table");
    expect(within(table).getAllByRole("row")).toHaveLength(4);
    expect(within(table).getByRole("columnheader", { name: "Revenue" }).className).toBe("num");
    expect(within(table).getByRole("cell", { name: "$2.0M" }).className).toBe("num");
    await userEvent.click(screen.getByRole("button", { name: "Show all 5 rows" }));
    expect(within(table).getAllByRole("row")).toHaveLength(6);
  });

  test("a card's preview shows its first rows and never asks for more", () => {
    render(<TableView t={tableVm(5)} rows={3} preview />);
    expect(screen.queryByTestId("table-all")).toBeNull();
  });

  test("a held row offers a comment on it, and a row with comments shows its pin", () => {
    const comment = vi.fn();
    render(
      <>
        <TableView
          t={tableVm(2)}
          comment={comment}
          pin={(anchor) => (anchor === "row:south1" ? <i>2</i> : null)}
        />
        <ContextMenuHost />
      </>,
    );
    const south = screen.getByRole("row", { name: /South/ });
    expect(south.textContent).toContain("2");
    fireEvent.contextMenu(south);
    fireEvent.click(screen.getByTestId("hold-comment"));
    expect(comment).toHaveBeenCalledWith({ anchor: "row:south1", label: "South", from: south });
  });
});

describe("a diagram", () => {
  test("boxes stand where the core put them, and an arrow ends in its head with its label", () => {
    const { container } = render(<DiagramView d={diagramVm()} />);
    const box = container.querySelector("rect.kbox");
    expect([box?.getAttribute("x"), box?.getAttribute("y"), box?.getAttribute("rx")]).toEqual([
      "100",
      "10",
      "10",
    ]);
    expect(container.querySelectorAll("polygon.kdia")).toHaveLength(1);
    expect(container.querySelector("path.kedge")?.getAttribute("d")).toBe("M160 54L160 103");
    expect(container.querySelector("polygon.ktip")).toBeTruthy();
    expect([...container.querySelectorAll(".kntext")].map((t) => t.textContent)).toEqual([
      "Refund asked",
      "Under",
      "30 days?",
    ]);
    expect(container.querySelector(".kelabel")?.textContent).toBe("yes");
    expect(screen.getByRole("img", { name: "Refund asked, Under 30 days?" })).toBeTruthy();
  });

  test("where comments are open each box is a button, and one with comments shows its pin at its corner", async () => {
    const comment = vi.fn();
    render(<DiagramView d={diagramVm()} comment={comment} pin={pinAtOk} />);
    const box = screen.getByRole("button", { name: "Comment on Under 30 days?" });
    await userEvent.click(box);
    box.focus();
    await userEvent.keyboard("{Enter}");
    const asked = [{ anchor: "node:ok", label: "Under 30 days?", from: box }];
    expect(comment.mock.calls).toEqual([asked, asked]);
    const corner = screen.getByText("1").parentElement;
    expect([corner?.style.left, corner?.style.top]).toEqual(["220px", "110px"]);
  });
});

describe("a slide", () => {
  test("a title alone is a cover, words beside a chart split it, and columns show their figures", () => {
    const { rerender } = render(<SlideCard s={slideVm({ title: "Q4 plan" })} v={v} />);
    expect(screen.getByTestId("slide").dataset.form).toBe("cover");
    rerender(<SlideCard s={slideVm({ title: "Revenue", text: "Up 18%", chart: chartVm() })} v={v} />);
    expect(screen.getByTestId("slide").dataset.form).toBe("split");
    expect(screen.getByTestId("chart").className).toBe("kchart fill");
    rerender(
      <SlideCard
        s={slideVm({ title: "Three tiers", columns: [{ title: "Team", value: "$12", text: "per seat" }] })}
        v={v}
      />,
    );
    expect(screen.getByTestId("slide").dataset.form).toBe("stack");
    expect(screen.getByText("$12").tagName).toBe("B");
  });

  test("a slide's picture comes from the version's own files", () => {
    render(<SlideCard s={slideVm({ title: "Team", text: "Who", image: "img/team.png" })} v={v} />);
    const img = screen.getByTestId("slide").querySelector("img");
    expect(img?.getAttribute("src")).toBe("/v1/artifacts/p1/q4/raw?version=2&path=img%2Fteam.png");
  });
});

describe("media", () => {
  test("a picture, a video and a sound play from the version's files, with the caption under them", () => {
    const { container, rerender } = render(<MediaView item={mediaVm({ caption: "The launch" })} v={v} />);
    expect(screen.getByRole("img", { name: "The launch" }).getAttribute("src")).toBe(
      "/v1/artifacts/p1/q4/raw?version=2&path=hero.png",
    );
    expect(container.querySelector("figcaption")?.textContent).toBe("The launch");
    rerender(<MediaView item={mediaVm({ media: "video", file: "demo.mp4" })} v={v} />);
    expect(container.querySelector("video")?.hasAttribute("controls")).toBe(true);
    rerender(<MediaView item={mediaVm({ media: "video", file: "demo.mp4" })} v={v} still />);
    expect(container.querySelector("video")?.hasAttribute("controls")).toBe(false);
    rerender(<MediaView item={mediaVm({ media: "sound", file: "intro.m4a" })} v={v} />);
    expect(container.querySelector("audio")?.getAttribute("src")).toBe(
      "/v1/artifacts/p1/q4/raw?version=2&path=intro.m4a",
    );
  });
});

test("a body's anchors are its slides, rows, boxes, items and named sections, in order", () => {
  const b = bodyVm({
    slides: [slideVm({ id: "cover" })],
    table: tableVm(1),
    diagram: diagramVm(),
    items: [mediaVm()],
    sections: [
      { anchor: "", label: "", markdown: "Intro" },
      { anchor: "section:goals", label: "Goals", markdown: "# Goals" },
    ],
  });
  expect(anchorsOf(b)).toEqual([
    "slide:cover",
    "row:north0",
    "node:ask",
    "node:ok",
    "item:hero",
    "section:goals",
  ]);
  expect(anchorsOf(null)).toEqual([]);
});
