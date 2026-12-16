package artifact

import (
	"strings"
	"testing"
)

func files(entry, body string, more ...string) []File {
	out := []File{{Path: entry, Data: []byte(body)}}
	for _, p := range more {
		out = append(out, File{Path: p, Data: []byte("x")})
	}
	return out
}

func TestKindEntriesAreFoundByName(t *testing.T) {
	cases := []struct {
		kind  string
		paths []string
		want  string
		err   string
	}{
		{"deck", []string{"deck.json", "a.png"}, "deck.json", ""},
		{"deck", []string{"slides.json"}, "", "a deck is deck.json"},
		{"chart", []string{"chart.json"}, "chart.json", ""},
		{"diagram", []string{"notes.md"}, "", "a diagram is diagram.json"},
		{"table", []string{"table.csv", "table.json"}, "table.json", ""},
		{"table", []string{"weekly.csv"}, "weekly.csv", ""},
		{"table", []string{"a.csv", "b.csv"}, "", "found 2"},
		{"media", []string{"media.json", "a.png"}, "media.json", ""},
		{"media", []string{"clip.MP4", "notes.md"}, "clip.MP4", ""},
		{"media", []string{"a.png", "b.png"}, "", "found 2"},
		{"sheet", []string{"x"}, "", "kind is one of doc, html, deck, table, chart, diagram, media"},
	}
	for _, c := range cases {
		got, err := Entry(c.kind, c.paths)
		if got != c.want || (c.err == "") != (err == nil) || (err != nil && !strings.Contains(err.Error(), c.err)) {
			t.Errorf("Entry(%s, %v) = %q, %v; want %q, %q", c.kind, c.paths, got, err, c.want, c.err)
		}
	}
}

func TestKindsThatPassTheirSchema(t *testing.T) {
	cases := []struct{ kind, entry, body string }{
		{"deck", "deck.json", `{"slides":[
			{"id":"cover","eyebrow":"Billing web","title":"Q4 plan","subtitle":"Pricing and revenue"},
			{"id":"rev","title":"+18%","chart":{"type":"bar","labels":["Q2","Q3","Q4"],"series":[{"values":[1.1,1.17,1.3]}],"prefix":"$","suffix":"M"}},
			{"id":"tiers","columns":[{"title":"Starter","value":"$0"},{"title":"Team","value":"$12","text":"A seat"}]},
			{"id":"chg","points":["Starter stays free"]},
			{"id":"shot","image":"pics/page.png"}]}`},
		{"table", "table.json", `{"title":"Weekly revenue","columns":[{"label":"Week"},{"label":"New","prefix":"$","suffix":"k","decimals":1}],
			"rows":[["Week 49",12.4],["Week 50",null],["Week 51",true]]}`},
		{"table", "weekly.csv", "Week,New\n\"Week 49\",12.4\nWeek 50,14\n"},
		{"chart", "chart.json", `{"type":"line","labels":["a","b"],"series":[{"name":"x","values":[1,null]},{"name":"y","values":[2,3]}]}`},
		{"chart", "chart.json", `{"type":"pie","labels":["a","b"],"series":[{"values":[0,3]}]}`},
		{"diagram", "diagram.json", `{"title":"Refund flow","direction":"right","nodes":[{"id":"ask","label":"Customer asks"},
			{"id":"small","label":"Under €50?","shape":"diamond"}],"edges":[{"from":"ask","to":"small","label":"then"}]}`},
		{"media", "media.json", `{"items":[{"file":"before.png","caption":"Today"},{"id":"walk","file":"walk.mp4"}]}`},
		{"media", "clip.mp4", ``},
	}
	for _, c := range cases {
		if err := CheckKind(c.kind, c.entry, files(c.entry, c.body, "pics/page.png", "before.png", "walk.mp4")); err != nil {
			t.Errorf("%s %s: %v", c.kind, c.entry, err)
		}
	}
}

func TestKindRefusalsNameTheFieldAndWhatItAllows(t *testing.T) {
	cases := []struct{ kind, entry, body, want string }{
		{
			"deck", "deck.json", `{"slides":[{"id":"a","subtitel":"x","title":"t"}]}`,
			`deck.json: slides[0]: "subtitel" is not a field here (the fields are id, eyebrow, title, subtitle, text, points, columns, chart, image)`,
		},
		{"deck", "deck.json", `{"slides":[{"id":"a","title":"t"},{"id":"a","title":"u"}]}`, `slides[1].id: "a" is already an earlier slide's id`},
		{"deck", "deck.json", `{"slides":[{"id":"a"}]}`, "slides[0]: a slide shows at least one of title"},
		{"deck", "deck.json", `{"slides":[{"id":"a","image":"gone.png"}]}`, `slides[0].image: "gone.png" is not a file in the artifact's folder`},
		{"deck", "deck.json", `{"slides":[{"id":"a b","points":["1","2","3","4","5","6","7","8","9"]}]}`, `slides[0].points: has 1 to 8 items (it has 9)`},
		{"deck", "deck.json", `{"slides":[]}`, "slides: has 1 to 60 items (it has 0)"},
		{"deck", "deck.json", `[1]`, "deck.json is a JSON object"},
		{"deck", "deck.json", `{"slides":[{"id":"a","title":"t"}]} {}`, "more than one JSON value"},
		{"table", "table.json", `{"columns":[{"label":"A"},{"label":"B"}],"rows":[["x"]]}`, "rows[0]: has one cell a column: 2, not 1"},
		{"table", "table.json", `{"columns":[{"label":"A","decimals":9}],"rows":[[{"x":1}]]}`, "columns[0].decimals: is a whole number from 0 to 6"},
		{"table", "t.csv", "A,B\n1\n", "line 2"},
		{"chart", "chart.json", `{"type":"pie","labels":["a"],"series":[{"name":"x","values":[1]},{"name":"y","values":[1]}]}`, "a pie has one series"},
		{"chart", "chart.json", `{"type":"bar","labels":["a","b"],"series":[{"values":[1]}],"stacked":"yes"}`, "has one value a label: 2, not 1"},
		{"chart", "chart.json", `{"type":"scatter","labels":["a"],"series":[{"values":[1]}]}`, `type: is one of bar, line, area, pie, not "scatter"`},
		{"diagram", "diagram.json", `{"nodes":[{"id":"a","label":"A","shape":"cloud"}],"edges":[{"from":"a","to":"b"}]}`, `edges[0].to: "b" is not the id of a box`},
		{"diagram", "diagram.json", `{"nodes":[{"id":"a","label":"A"}],"edges":[{"from":"a","to":"a"}]}`, "not one to itself"},
		{"media", "media.json", `{"items":[{"file":"notes.md"}]}`, `items[0].file: "notes.md" is not a picture`},
		{"media", "media.json", `{"items":[{"file":"a.png"},{"id":"a","file":"b.png"}]}`, `"a" is already an earlier item's id`},
	}
	for _, c := range cases {
		err := CheckKind(c.kind, c.entry, files(c.entry, c.body, "a.png", "b.png", "notes.md"))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s %s: %v; want %q", c.kind, c.body, err, c.want)
		}
	}
}

func TestARefusalNamesEightProblemsAtMost(t *testing.T) {
	var b strings.Builder
	b.WriteString(`{"slides":[`)
	for i := range 20 {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(`{"id":"-"}`)
	}
	b.WriteString(`]}`)
	err := CheckKind("deck", "deck.json", files("deck.json", b.String()))
	if err == nil || strings.Count(err.Error(), "; ") != maxProblems-1 {
		t.Fatalf("want %d problems: %v", maxProblems, err)
	}
}

func TestAnItemWithNoIDTakesItsFilesName(t *testing.T) {
	for in, want := range map[string]string{"pics/Before shot.png": "Before-shot", "a.b.mp4": "a-b", "x_1.wav": "x_1"} {
		if got := ItemID(in); got != want {
			t.Errorf("ItemID(%q) = %q, want %q", in, got, want)
		}
	}
}
