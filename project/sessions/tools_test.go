package sessions

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"example.com/app/shared/db/gen/store"
)

func pgvalText(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }

func TestToolRefusesAToolThatIsNotASessionTool(t *testing.T) {
	t.Parallel()
	for _, tool := range []string{"", "sessions_delete", "SESSIONS_LIST", "post_progress"} {
		out, err := newTestService(&fakeHost{}).Tool(context.Background(), store.Run{}, store.Thread{ID: "th_1"}, tool, nil)
		if err == nil || out != "" {
			t.Fatalf("Tool(%q) = %q, %v, want a refusal", tool, out, err)
		}
		if code := codeOf(t, err); code != "not_found" {
			t.Fatalf("Tool(%q) code = %q, want not_found", tool, code)
		}
	}
}
