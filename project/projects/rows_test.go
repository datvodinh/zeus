package projects

import (
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"example.com/app/shared/common/stategit"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestPreview(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, text string
		files      int
		want       string
	}{
		{"plain text stays", "Deployed the fix.", 0, "Deployed the fix."},
		{"a link becomes its title", "See [the pull request](https://example.com/pr/1) now", 0, "See the pull request now"},
		{"bold and code marks go", "**Done**: ran `go test` and __passed__", 0, "Done: ran go test and passed"},
		{"a heading loses its marks", "## Summary\nAll good", 0, "Summary All good"},
		{"a quote and a list lose their marks", "> quoted\n- one\n* two\n+ three", 0, "quoted one two three"},
		{"runs of space collapse", "a \t b\n\n\nc", 0, "a b c"},
		{"a star inside a word stays", "2 * 3 = 6", 0, "2 * 3 = 6"},
		{"empty", "", 0, ""},
		{"only space", " \n ", 0, ""},
		{"only one file", "", 1, "1 file"},
		{"only files", "  ", 12, "12 files"},
		{"text wins over files", "see attached", 3, "see attached"},
	}
	for _, c := range cases {
		if got := preview(c.text, c.files); got != c.want {
			t.Errorf("%s: preview(%q, %d) = %q, want %q", c.name, c.text, c.files, got, c.want)
		}
	}
}

func TestPreviewCutsAt140CharactersNotBytes(t *testing.T) {
	t.Parallel()
	if got := preview(strings.Repeat("a", 140), 0); got != strings.Repeat("a", 140) {
		t.Errorf("140 characters were cut to %d", utf8.RuneCountInString(got))
	}
	got := preview(strings.Repeat("é", 500), 0)
	if utf8.RuneCountInString(got) != 140 || !strings.HasSuffix(got, "…") || !utf8.ValidString(got) {
		t.Errorf("a long post became %d characters ending %q", utf8.RuneCountInString(got), got[len(got)-3:])
	}
	got = preview(strings.Repeat("a", 138)+" bcd", 0)
	if got != strings.Repeat("a", 138)+"…" {
		t.Errorf("a cut that ends on a space kept it: %q", got[130:])
	}
	if got := preview(strings.Repeat("x", 1<<20), 0); utf8.RuneCountInString(got) != 140 {
		t.Errorf("a megabyte post became %d characters", utf8.RuneCountInString(got))
	}
}

func TestItoaMatchesStrconv(t *testing.T) {
	t.Parallel()
	for _, n := range []int{0, 1, 9, 10, 11, 99, 100, 12345, 1 << 40} {
		if got := itoa(n); got != strconv.Itoa(n) {
			t.Errorf("itoa(%d) = %q", n, got)
		}
	}
}

func TestAvatarLook(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{"glasses-2": "glasses", "hard-hat-3": "hard-hat", "classic": "classic", "": "", "-1": "-1"} {
		if got := avatarLook(in); got != want {
			t.Errorf("avatarLook(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFnv32IsFNV1a(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]uint32{"": 0x811c9dc5, "a": 0xe40c292c, "foobar": 0xbf9cf968} {
		if got := fnv32(in); got != want {
			t.Errorf("fnv32(%q) = %#x, want %#x", in, got, want)
		}
	}
}

func TestCheckAvatar(t *testing.T) {
	t.Parallel()
	for _, ok := range []string{"", "classic-1", "scarf-3"} {
		if err := checkAvatar(ok); err != nil {
			t.Errorf("checkAvatar(%q): %v", ok, err)
		}
	}
	for _, bad := range []string{"classic", "classic-4", "Classic-1", "wizard-1"} {
		wantCode(t, checkAvatar(bad), "bad_request")
	}
}

func TestProjectPBCarriesTheRow(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC)
	p := store.Project{
		ID: "p1", Name: "Web", Instructions: "be kind", CreatedAt: pgtype.Timestamptz{Time: at, Valid: true},
		Repos: []string{"acme/web"}, Machines: []string{"mac"}, Env: "prod", SessionVisibility: "tree", Icon: "globe", Color: "teal",
		Avatar: "cap-1", Pinned: true, Muted: true, Archived: true, CoordinatorMachine: "m1", CoordinatorStandby: "m2", StandbyFor: "m3",
		Repository: "acme/web",
	}
	got := projectPB(p, 4)
	want := &pb.Project{
		Id: "p1", Name: "Web", Instructions: "be kind", CreatedMs: at.UnixMilli(), NeedsYou: 4, Repos: []string{"acme/web"},
		Machines: []string{"mac"}, Env: "prod", SessionVisibility: "tree", Icon: "globe", Color: "teal", Avatar: "cap-1",
		Pinned: true, Muted: true, Archived: true, CoordinatorMachine: "m1", CoordinatorStandby: "m2", StandbyFor: "m3",
		Repository: "acme/web", IntegrationBranch: stategit.IntegrationBranch,
	}
	if got.String() != want.String() {
		t.Fatalf("projectPB =\n%v\nwant\n%v", got, want)
	}
	if b := projectPB(store.Project{ID: "p2"}, 0).IntegrationBranch; b != "" {
		t.Errorf("a project with no repository has integration branch %q", b)
	}
}

func TestLatestIsTheLastMessageElseTheCreation(t *testing.T) {
	t.Parallel()
	if got := latest(&pb.Project{CreatedMs: 5}); got != 5 {
		t.Errorf("latest with no message = %d, want 5", got)
	}
	if got := latest(&pb.Project{CreatedMs: 5, LastMessage: &pb.LastMessage{AtMs: 9}}); got != 9 {
		t.Errorf("latest with a message = %d, want 9", got)
	}
	if got := latest(&pb.Project{CreatedMs: 5, LastMessage: &pb.LastMessage{}}); got != 5 {
		t.Errorf("latest with an undated message = %d, want 5", got)
	}
}
