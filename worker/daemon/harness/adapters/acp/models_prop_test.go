package acp

import (
	"encoding/json"
	"reflect"
	"testing"

	"pgregory.net/rapid"
)

// Bug: newer agents report their models as an option of the session, not in a field of its own, and none was listed.
// Property: the models are the same whichever way an agent reports them.
func TestModelsAreTheSameHoweverReported(t *testing.T) {
	t.Parallel()
	type object = map[string]any
	word := rapid.StringMatching(`[a-z]{1,4}(/[a-z]{1,4})?`)
	model := rapid.Custom(func(t *rapid.T) [3]string {
		return [3]string{word.Draw(t, "id"), word.Draw(t, "name"), word.Draw(t, "description")}
	})
	rapid.Check(t, func(t *rapid.T) {
		groups := rapid.SliceOfN(rapid.SliceOfN(model, 1, 3), 1, 4).Draw(t, "models")
		grouped := rapid.Bool().Draw(t, "grouped")
		var field, choices []object
		for _, g := range groups {
			var in []object
			for _, m := range g {
				field = append(field, object{"modelId": m[0], "name": m[1], "description": m[2]})
				in = append(in, object{"value": m[0], "name": m[1], "description": m[2]})
			}
			if grouped {
				in = []object{{"group": "g", "name": "A group", "options": in}}
			}
			choices = append(choices, in...)
		}
		current := rapid.SampledFrom(field).Draw(t, "current")["modelId"]
		option := object{"id": "model", "name": "Model", "category": "model", "type": "select", "currentValue": current, "options": choices}
		switch rapid.IntRange(0, 2).Draw(t, "called") {
		case 1:
			delete(option, "category")
		case 2:
			option["id"] = "llm"
		}
		others := []object{
			{"id": "mode", "category": "mode", "type": "select", "currentValue": "build", "options": []object{{"value": "build", "name": "build"}}},
			{"id": "fast", "category": "speed", "type": "boolean", "currentValue": true},
		}
		read := func(result object) *sessModels {
			b, _ := json.Marshal(result)
			var s session
			if err := json.Unmarshal(b, &s); err != nil {
				t.Fatal(err)
			}
			return s.models()
		}
		models := object{"currentModelId": current, "availableModels": field}
		was := read(object{"models": models})
		if is := read(object{"configOptions": append(others, option)}); !reflect.DeepEqual(is, was) {
			t.Fatalf("as an option they are %+v, not %+v", is, was)
		}
		if is := read(object{"configOptions": others, "models": models}); !reflect.DeepEqual(is, was) {
			t.Fatalf("beside other options they are %+v, not %+v", is, was)
		}
		if is := read(object{"configOptions": others}); is != nil {
			t.Fatalf("an agent that lists none has %+v", is)
		}
	})
}
