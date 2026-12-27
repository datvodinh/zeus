package files

import (
	"path"
	"slices"
	"strings"
	"testing"

	"pgregory.net/rapid"

	pb "example.com/app/shared/gen/protocolv1"
)

// Bug: the files that the broker renders have no moment of their own, so each answer listed them in another order, and
// every app took that for a new list. Property: whatever files there are and in whatever order they are read, a listing
// is the same: the newest first, or the folders first and then by name.
func TestAListingHasOneOrder(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		paths := rapid.SliceOfNDistinct(rapid.StringMatching(`([aAb]/)?[aAbB]\.md`), 1, 12, rapid.ID[string]).Draw(rt, "paths")
		read := make([]*pb.FileEntry, len(paths))
		for i, p := range paths {
			read[i] = &pb.FileEntry{
				Path: p, Name: path.Base(p), Kind: rapid.SampledFrom([]string{"dir", "file"}).Draw(rt, "kind"),
				ModifiedMs: rapid.Int64Range(0, 2).Draw(rt, "moment"),
			}
		}
		again := rapid.Permutation(read).Draw(rt, "read again")
		order := rapid.SampledFrom([]string{"", newestFirst}).Draw(rt, "order")
		inOrder(read, order)
		inOrder(again, order)
		if !slices.Equal(read, again) {
			rt.Fatalf("the same files are listed as %v and then as %v", read, again)
		}
		for i, b := range read[1:] {
			a := read[i]
			if order == newestFirst && a.ModifiedMs < b.ModifiedMs {
				rt.Fatalf("%v is older than %v and stands before it", a, b)
			}
			if order == "" && (a.Kind > b.Kind || a.Kind == b.Kind && strings.ToLower(a.Name) > strings.ToLower(b.Name)) {
				rt.Fatalf("%v stands before %v", a, b)
			}
		}
	})
}
