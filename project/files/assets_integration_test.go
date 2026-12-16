//go:build integration

package files

import (
	"context"
	"strings"
	"testing"

	"example.com/app/project/assets"
	pb "example.com/app/shared/gen/protocolv1"
)

const picture = "\x89PNG\r\n\x1a\n\x00\x00"

func assetWorld(t *testing.T) (*world, *fakeAssets) {
	t.Helper()
	w := newWorld(t)
	a := newFakeAssets()
	w.s.UseAssets(a)
	return w, a
}

func (w *world) ref(p string) (assets.Ref, bool) {
	w.t.Helper()
	b, ok := w.git.file(p + assets.RefSuffix)
	if !ok {
		return assets.Ref{}, false
	}
	r, err := assets.ParseRef([]byte(b))
	if err != nil {
		w.t.Fatalf("reference file of %s: %v", p, err)
	}
	return r, true
}

func TestABinaryIsAnAssetWithAReferenceInGit(t *testing.T) {
	w, a := assetWorld(t)
	w.put2("shots/home.png", picture)
	if b := w.row2("shots/home.png"); b != assetBlob+shaHex([]byte(picture)) {
		t.Fatalf("blob = %q", b)
	}
	if string(a.objs["pg/shots/home.png"]) != picture {
		t.Fatal("the object is not in the project's folder as it is")
	}
	r, ok := w.ref("shots/home.png")
	if !ok || r.Object != "shots/home.png" || r.Size != int64(len(picture)) || r.Type != "image/png" || r.SHA256 != shaHex([]byte(picture)) {
		t.Fatalf("reference %+v (%v)", r, ok)
	}
	if n := w.blobCount(); n != 0 {
		t.Errorf("%d sealed blobs, want none", n)
	}
	if got := w.read2("shots/home.png"); got != picture {
		t.Errorf("read back %q", got)
	}
	w.put("p1.png", picture)
	if len(a.objs) != 1 {
		t.Error("a project with no repository wrote to the bucket folder")
	}
}

func TestAFileThatBecomesTextMovesFromTheBucketFolderToGit(t *testing.T) {
	w, a := assetWorld(t)
	w.put2("notes/keys.md", "token ghp_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\n")
	if _, ok := w.ref("notes/keys.md"); !ok {
		t.Fatal("text holding a secret has no reference file")
	}
	w.put2("notes/keys.md", "the token is in the connection \"gh\"\n")
	if _, ok := w.ref("notes/keys.md"); ok {
		t.Error("the reference file stayed")
	}
	if _, ok := a.objs["pg/notes/keys.md"]; ok {
		t.Error("the object stayed")
	}
	if got, ok := w.git.file("notes/keys.md"); !ok || !strings.Contains(got, "connection") {
		t.Errorf("branch has %q (%v)", got, ok)
	}
}

func TestDeletingAnAssetRemovesItsObjectAndReference(t *testing.T) {
	w, a := assetWorld(t)
	w.put2("logo.png", picture)
	if err := w.s.Delete(context.Background(), &pb.FileDelete{Project: "pg", Path: "logo.png"}); err != nil {
		t.Fatal(err)
	}
	if _, ok := w.ref("logo.png"); ok {
		t.Error("the reference file stayed")
	}
	if len(a.objs) != 0 || w.row2("logo.png") != "" || w.row2(trashDir+"logo.png") != "" {
		t.Errorf("left behind: objects %v, row %q", a.objs, w.row2(trashDir+"logo.png"))
	}
}

func TestSyncIndexesWhatRunsWriteThroughTheMount(t *testing.T) {
	w, a := assetWorld(t)
	ctx := context.Background()
	a.objs["pg/renders/frame.png"] = []byte(picture)
	w.s.Sync(ctx)
	if b := w.row2("renders/frame.png"); b != assetBlob+shaHex([]byte(picture)) {
		t.Fatalf("blob = %q", b)
	}
	if _, ok := w.ref("renders/frame.png"); !ok {
		t.Fatal("no reference file for the written object")
	}
	delete(a.objs, "pg/renders/frame.png")
	w.s.Sync(ctx)
	if w.row2("renders/frame.png") != "" {
		t.Error("a removed object is still listed")
	}
	if _, ok := w.ref("renders/frame.png"); ok {
		t.Error("its reference file stayed")
	}
}

// single-writer: a reference file changed on the branch counts once a person keeps it.
func TestAKeptReferenceFollowsItsAsset(t *testing.T) {
	w, a := assetWorld(t)
	ctx := context.Background()
	a.objs["pg/renders/frame.png"] = []byte(picture)
	ref := assets.Ref{Object: "renders/frame.png", Size: int64(len(picture)), Type: "image/png", SHA256: shaHex([]byte(picture))}
	if err := w.s.Import(ctx, "pg", GitFolder+"renders/frame.png"+assets.RefSuffix, ref.Render(), true, "Dat"); err != nil {
		t.Fatal(err)
	}
	if b := w.row2("renders/frame.png"); b != assetBlob+ref.SHA256 {
		t.Fatalf("blob = %q", b)
	}
	ref.Object = "renders/other.png"
	if err := w.s.Import(ctx, "pg", GitFolder+"renders/frame.png"+assets.RefSuffix, ref.Render(), true, "Dat"); err != nil {
		t.Fatal(err)
	}
	if w.row2("renders/other.png") != "" {
		t.Error("a reference file naming another object was taken")
	}
	w.put2("draft.png", picture)
	if err := w.s.Import(ctx, "pg", GitFolder+"draft.png"+assets.RefSuffix, nil, false, "Dat"); err != nil {
		t.Fatal(err)
	}
	if w.row2("draft.png") != "" || a.objs["pg/draft.png"] != nil {
		t.Errorf("a kept removal left row %q, object %v", w.row2("draft.png"), a.objs["pg/draft.png"] != nil)
	}
}

func TestSyncMovesSealedBinariesToTheBucketFolder(t *testing.T) {
	w, a := assetWorld(t)
	ctx := context.Background()
	w.s.UseAssets(nil)
	w.put2("old.png", picture)
	w.s.UseAssets(a)
	before := w.row2("old.png")
	if !sealed(before) {
		t.Fatalf("written before the bucket: %q", before)
	}
	w.s.Sync(ctx)
	if b := w.row2("old.png"); !inAssets(b) {
		t.Fatalf("not moved: %q", b)
	}
	if _, ok := w.ref("old.png"); !ok || string(a.objs["pg/old.png"]) != picture {
		t.Error("no object or reference after the move")
	}
	if n := w.blobCount(); n != 0 {
		t.Errorf("%d sealed blobs left", n)
	}
}
