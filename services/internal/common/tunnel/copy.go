package tunnel

// A project's standby computer keeps a copy of it (ADR 0007). The broker asks the computer that holds the project for
// a snapshot, piece by piece as in a move, and hands each piece to the standby, which keeps the whole sealed in one
// file beside its records and never in them: a copy does nothing until the standby takes the project over.
const (
	// KindCopyMark asks the computer that holds a project what state it is in: body is the project's id, the answer
	// a mark that changes whenever the project's row or one of its streams does.
	KindCopyMark = "copy.mark"
	// KindCopyOutBegin opens a snapshot of the project in body to give: nothing is held still and nothing leaves.
	// The answer is the snapshot's mark. Its pieces are asked for with move.out.next and it ends with move.out.abort.
	KindCopyOutBegin = "copy.out.begin"
	// KindCopyBegin starts keeping a copy: body is a CopyBegin as JSON. The copy there before stays until the commit.
	KindCopyBegin = "copy.begin"
	// KindCopyPiece is the next piece: body is the HostFrame the giving computer made.
	KindCopyPiece = "copy.piece"
	// KindCopyCommit keeps the copy in place of the one before; KindCopyAbort gives it up. Body is the project's id.
	KindCopyCommit = "copy.commit"
	KindCopyAbort  = "copy.abort"
	// KindCopyList asks which copies a computer keeps: the answer is a JSON object of CopyBegin by project id.
	KindCopyList = "copy.list"
	// KindCopyDrop removes the copy of the project in body.
	KindCopyDrop = "copy.drop"
	// KindCopyHead is the first record in a kept copy: its body is the CopyBegin.
	KindCopyHead = "copy.head"
)

// CopyBegin names a copy: the project, the schema version its rows are in, the mark of the state it was taken in and
// the computer it was taken from.
type CopyBegin struct {
	Project string `json:"project"`
	Schema  int64  `json:"schema"`
	Mark    string `json:"mark"`
	From    string `json:"from"`
}
