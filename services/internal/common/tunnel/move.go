package tunnel

// A project's records carried from the broker to the computer that will hold them (internal/project/carry). The
// broker begins, sends the rows and the blobs, and asks the computer to keep them; each step is a call, so they
// arrive in order. A computer takes one project at a time.
const (
	// KindMoveBegin starts taking a project: body is a MoveBegin as JSON. What an earlier try left there is dropped.
	KindMoveBegin = "move.begin"
	// KindMoveRows is a batch of rows for the table in stream: body is a JSON array of rows.
	KindMoveRows = "move.rows"
	// KindMoveBlob is the next piece of the blob named in stream; KindMoveBlobEnd is its end.
	KindMoveBlob    = "move.blob"
	KindMoveBlobEnd = "move.blob.end"
	// KindMoveCommit keeps what was sent: body is the project's id. Nothing is kept before it.
	KindMoveCommit = "move.commit"
	// KindMoveAbort gives the project up: body is its id. What was sent goes, also when it was kept already.
	KindMoveAbort = "move.abort"
	// KindMoveDone says the broker has let go of the project in body: the computer sends its row to the apps.
	KindMoveDone = "move.done"
)

// MoveBegin names the project and the schema version its rows are in.
type MoveBegin struct {
	Project string `json:"project"`
	Schema  int64  `json:"schema"`
}
