package doors

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"example.com/app/worker/daemon/runenv"
)

// Property: the arguments of a call that are kept have no value of a connection in them, whatever they are, and its
// tool gets them as the program gave them. A mark that the program wrote itself never becomes a value.
func TestACallsValuesAreOnlyForItsTool(t *testing.T) {
	t.Parallel()
	const call = "stay.p1.c7"
	rapid.Check(t, func(t *rapid.T) {
		secret := rapid.StringMatching(`[0-3"\\<é\n]{4,9}`)
		given := Given{Values: map[string]string{"A": secret.Draw(t, "A"), "B": secret.Draw(t, "B"), "A_B": secret.Draw(t, "A_B")}}
		forged := rapid.SampledFrom([]string{"[redacted A in " + call + "]", "[redacted B]", "[redacted A in stay.p1.c8]", " in " + call + "]"})
		text := rapid.Custom(func(t *rapid.T) string {
			parts := rapid.SliceOfN(rapid.OneOf(rapid.StringMatching(`[a-z 0-3"]{0,5}`), rapid.SampledFrom([]string{given.Values["A"], given.Values["B"], given.Values["A_B"]}), forged), 0, 5)
			return strings.Join(parts.Draw(t, "parts"), "")
		})
		args := map[string]any{
			"text": text.Draw(t, "text"), "n": json.Number("12345678901234567890"), text.Draw(t, "name"): []any{text.Draw(t, "in a list"), nil, true},
			"deep": map[string]any{"er": text.Draw(t, "deeper")},
		}
		raw, err := json.Marshal(args)
		if err != nil {
			t.Fatal(err)
		}
		values, _ := given.split()
		d := &Doors{hide: runenv.NewRedactor(values)}
		kept := d.Veil(raw, call)
		for name, v := range given.Values {
			if quoted, _ := json.Marshal(v); strings.Contains(kept, strings.Trim(string(quoted), `"`)) || strings.Contains(kept, v) {
				t.Fatalf("%s is in %s", name, kept)
			}
		}
		got := value(t, given.Unveil(kept, call))
		want := value(t, []byte(Texts(string(raw), func(s string) string { return strings.ReplaceAll(s, " in "+call+"]", " in "+call+" ]") })))
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("the tool gets\n%v\nand the program gave\n%v\nkept as %s", got, want, kept)
		}
	})
}

// value is a JSON value with its numbers as they are written.
func value(t *rapid.T, raw []byte) (v any) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil {
		t.Fatalf("%v in %s", err, raw)
	}
	return v
}

func TestArgumentsWithoutAValueStayAsTheyAre(t *testing.T) {
	t.Parallel()
	given := Given{Values: map[string]string{"TOKEN": "tok-0123456789"}}
	d := &Doors{hide: runenv.NewRedactor(given.Values)}
	const plain = `{ "z": 1.0, "a": "<b>", "a": 2 }`
	if got := d.Veil(json.RawMessage(plain), "c1"); got != plain {
		t.Errorf("Veil = %s", got)
	}
	if got := string(given.Unveil(plain, "c1")); got != plain {
		t.Errorf("Unveil = %s", got)
	}
	kept := d.Veil(json.RawMessage(`{"text":"tok-0123456789"}`), "c1")
	if want := `{"text":"[redacted TOKEN in c1]"}`; kept != want {
		t.Errorf("Veil = %s", kept)
	}
	if got := string(Given{}.Unveil(kept, "c1")); got != kept {
		t.Errorf("without its value the mark becomes %s", got)
	}
	if got := d.Veil(json.RawMessage(`{"text":"tok-0123456789"`), "c1"); got != `{"text":"[redacted TOKEN in c1]"` {
		t.Errorf("what is no JSON becomes %s", got)
	}
}
