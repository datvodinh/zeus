import assert from "node:assert/strict";
import { test } from "node:test";
import { repo } from "../testkit/fixture.mjs";

const CHOICES = ["default", "mint", "sage", "rose", "sand"];
const value = (hex) => ({ $value: hex });

// A palette that keeps every contrast the check asks for, with room to spare.
function tokens() {
  const accent = { "on-dark": value("#000000"), "on-light": value("#ffffff") };
  for (const choice of CHOICES) {
    accent[`${choice}-dark`] = value("#88ccff");
    accent[`${choice}-light`] = value("#0044aa");
  }
  return {
    native: {
      color: {
        $type: "color",
        bg: value("#000000"),
        "bg-2": value("#0a0a0a"),
        "bg-3": value("#111111"),
        text: value("#ffffff"),
        "text-2": value("#aaaaaa"),
        "text-3": value("#444444"),
      },
      light: {
        bg: value("#ffffff"),
        "bg-2": value("#f5f5f5"),
        "bg-3": value("#eeeeee"),
        text: value("#000000"),
        "text-2": value("#555555"),
        "text-3": value("#666666"),
      },
      accent,
    },
  };
}

function check(change = () => {}, files = {}) {
  const t = tokens();
  change(t.native);
  const r = repo({ "design/tokens.json": JSON.stringify(t), ...files });
  r.git("add", "-A");
  const out = r.node("lint/colors.mjs");
  const problems = out.stderr.split("\n\n")[0].split("\n").filter(Boolean);
  return { ...out, problems };
}

function refuses(change, files, ...patterns) {
  const out = check(change, files);
  assert.equal(out.code, 1, out.out);
  assert.equal(out.problems.length, patterns.length, out.stderr);
  for (const [i, pattern] of patterns.entries()) assert.match(out.problems[i], pattern);
  assert.match(out.stderr, new RegExp(`colors: ${patterns.length} problem\\(s\\)`));
}

function passes(change, files) {
  const out = check(change, files);
  assert.equal(out.code, 0, out.out);
  assert.match(out.stdout, /^colors: tokens keep their contrast in both modes/);
}

test("tokens that keep their contrast and screens that write no color pass", () => {
  passes(undefined, {
    "apps/pwa/app/src/a.tsx": 'export const A = () => <a style={{ color: "var(--text)" }} />;\n',
    "apps/apple/App/Sources/A.swift": "let c = Theme.text\n",
  });
});

test("a color name present in only one mode is refused", () => {
  refuses(
    (n) => {
      n.color.line = value("#222222");
      n.light.wash = value("#fafafa");
    },
    {},
    /^design\/tokens\.json: native\.light has no "line"$/,
    /^design\/tokens\.json: native\.color has no "wash"$/,
  );
});

test("text that falls under 12 to 1 on any ground is refused, with the ratio it has", () => {
  refuses(
    (n) => {
      n.color.text = value("#bbbbbb");
    },
    {},
    /^design\/tokens\.json: dark text on bg is 10\.\d\d to 1, the spec asks for 12$/,
    /dark text on bg-2 is \d+\.\d\d to 1, the spec asks for 12/,
    /dark text on bg-3 is \d+\.\d\d to 1, the spec asks for 12/,
  );
});

test("the phone's grounds are held to the same contrast as the page's", () => {
  refuses(
    (n) => {
      n.color["phone-bg"] = value("#000000");
      n.color["phone-bg-2"] = value("#1c1c1e");
      n.color["phone-bg-3"] = value("#2c2c2e");
      n.light["phone-bg"] = value("#f5f5f7");
      n.light["phone-bg-2"] = value("#ffffff");
      n.light["phone-bg-3"] = value("#bbbbbb");
    },
    {},
    /light text on phone-bg-3 is \d+\.\d\d to 1, the spec asks for 12/,
    /light text-2 on phone-bg-3 /,
    /light text-3 on phone-bg-3 is \d\.\d\d to 1, the spec asks for 4\.5/,
  );
});

test("secondary text under 4.5 to 1 is refused in both modes, and the quietest text only in light", () => {
  refuses(
    (n) => {
      n.color["text-2"] = value("#555555");
      n.color["text-3"] = value("#222222");
    },
    {},
    /dark text-2 on bg is 2\.\d\d to 1, the spec asks for 4\.5/,
    /dark text-2 on bg-2 /,
    /dark text-2 on bg-3 /,
  );
  refuses(
    (n) => {
      n.light["text-3"] = value("#999999");
    },
    {},
    /light text-3 on bg is 2\.85 to 1, the spec asks for 4\.5/,
    /light text-3 on bg-2 /,
    /light text-3 on bg-3 /,
  );
});

test("an accent too faint on the page, or a label too faint on it, is refused", () => {
  refuses(
    (n) => {
      n.accent["rose-light"] = value("#ffaaaa");
    },
    {},
    /light accent rose on the page is 1\.\d\d to 1, the spec asks for 5$/,
    /light label on accent rose is 1\.\d\d to 1, the spec asks for 5\.65$/,
  );
  refuses(
    (n) => {
      n.accent["on-dark"] = value("#555555");
    },
    {},
    ...CHOICES.map((c) => new RegExp(`dark label on accent ${c} is \\d\\.\\d\\d to 1`)),
  );
});

test("a missing accent is named", () => {
  refuses(
    (n) => {
      delete n.accent["sand-dark"];
    },
    {},
    /^design\/tokens\.json: native\.accent has no "sand-dark"$/,
  );
});

test("a see-through color is judged as it lands on its ground", () => {
  passes((n) => {
    n.color.text = value("#fffffff2");
  });
  refuses(
    (n) => {
      n.color.text = value("#ffffff80");
    },
    {},
    /dark text on bg is 5\.\d\d to 1/,
    /dark text on bg-2 /,
    /dark text on bg-3 /,
  );
});

test("a color written in web code is refused, each way it can be written", () => {
  const out = check(undefined, {
    "apps/pwa/app/src/a.css":
      ".a { color: #fff; }\n.b { background: rgba(0, 0, 0, 0.5); }\n.c { color: hsl(200 50% 50%); }\n.d { color: white; }\n",
    "apps/pwa/app/src/a.tsx":
      'export const A = () => <b style={{ color: "#1a2b3c" }} />;\nconst fill = "#1a2b3cff";\n',
    "apps/pwa/packages/ui/src/b.ts": 'export const shade = "rgb(1, 2, 3)";\n',
    "apps/pwa/app/index.html": '<meta name="theme-color" content="#000000">\n',
  });
  assert.equal(out.code, 1);
  assert.deepEqual(
    out.problems.map((p) => p.split(": ")[0]),
    [
      "apps/pwa/app/index.html:1",
      "apps/pwa/app/src/a.css:1",
      "apps/pwa/app/src/a.css:2",
      "apps/pwa/app/src/a.css:3",
      "apps/pwa/app/src/a.css:4",
      "apps/pwa/app/src/a.tsx:1",
      "apps/pwa/app/src/a.tsx:2",
      "apps/pwa/packages/ui/src/b.ts:1",
    ],
  );
  assert.match(
    out.problems[1],
    /a color is written here; read a theme token instead: \.a \{ color: #fff; \}$/,
  );
});

test("a color written in Swift is refused, each way it can be written", () => {
  const out = check(undefined, {
    "apps/apple/App/Sources/A.swift":
      "let a = Color.white\nlet b: Color = .black\nlet c = Color(red: 1, green: 0, blue: 0)\nlet d = UIColor(white: 0.5, alpha: 1)\nlet e = Color(hex: 0xFF0000)\n",
    "apps/apple/Widgets/Sources/W.swift": "let a = NSColor(srgbRed: 1, green: 1, blue: 1, alpha: 1)\n",
    "apps/apple/Shared/Sources/S.swift": "view.foregroundStyle(.white)\n",
  });
  assert.equal(out.code, 1);
  assert.deepEqual(
    out.problems.map((p) => p.split(": ")[0]),
    [
      "apps/apple/App/Sources/A.swift:1",
      "apps/apple/App/Sources/A.swift:2",
      "apps/apple/App/Sources/A.swift:3",
      "apps/apple/App/Sources/A.swift:4",
      "apps/apple/App/Sources/A.swift:5",
      "apps/apple/Shared/Sources/S.swift:1",
      "apps/apple/Widgets/Sources/W.swift:1",
    ],
  );
});

test("the theme files, generated files and files outside the apps may write colors", () => {
  passes(undefined, {
    "apps/pwa/app/src/styles/theme.css": ":root { --bg: #000000; }\n",
    "apps/pwa/packages/ui/src/tokens.gen.css": ":root { --bg: #000; }\n",
    "apps/pwa/packages/ui/src/gen/x.ts": 'export const c = "#fff";\n',
    "apps/apple/Shared/Sources/DesignSystem/Theme/Theme.swift": "let bg = Color(hex: 0x000000)\n",
    "apps/apple/Shared/Sources/Tokens/Palette.swift": "let bg = Color(red: 0, green: 0, blue: 0)\n",
    "apps/apple/Shared/Sources/Palette.gen.swift": "let bg = Color.black\n",
    "apps/landing/src/a.css": ".a { color: #fff; }\n",
    "apps/pwa/app/src/readme.md": "#fff\n",
    "apps/pwa/app/src/data.json": '{"c": "#fff"}\n',
    "broker/a.go": 'const c = "#fff"\n',
  });
});

test("a color named in a comment, a string, a link or an entity is not a color", () => {
  passes(undefined, {
    "apps/pwa/app/src/a.tsx": [
      "// the old #fff background",
      "/* rgba(0, 0, 0, 0.5) */ export const a = 1;",
      " * black; in a block comment",
      '<a href="#abc">top</a>;',
      '<Link to="#def" id="#bed" />;',
      "const s = <b>&#169; &#xabc;</b>;",
      "const issue = '#12';",
    ].join("\n"),
    "apps/apple/App/Sources/A.swift":
      'let s = "paint it .white with Color(red: 1)"\nlet w = Font.system(size: 12, weight: .black)\nlet k = item.white\n/// Color.white in a doc comment\n',
  });
});

test("only tracked files are read", () => {
  const r = repo({ "design/tokens.json": JSON.stringify(tokens()) });
  r.git("add", "-A");
  r.write({ "apps/pwa/app/src/draft.css": ".a { color: #fff; }\n" });
  assert.equal(r.node("lint/colors.mjs").code, 0);
});

test("tokens that are missing or not JSON stop the check", () => {
  const none = repo();
  assert.notEqual(none.node("lint/colors.mjs").code, 0);
  const bad = repo({ "design/tokens.json": "{ not json" });
  const out = bad.node("lint/colors.mjs");
  assert.notEqual(out.code, 0);
  assert.doesNotMatch(out.stdout, /colors: tokens keep/);
});
