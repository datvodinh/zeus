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

// A project carried from one computer to another goes through the broker, which asks the computer that holds it for
// one piece after another and hands each to the computer that takes it.
const (
	// KindMoveOutBegin has a computer hold a project's rows still, ready to give them: body is the project's id. It
	// is not_found when the project is not there, and failed_precondition while work of the project is in flight.
	KindMoveOutBegin = "move.out.begin"
	// KindMoveOutNext asks for the next piece: the answer is a HostFrame (move.rows, move.blob or move.blob.end) for
	// the computer that takes the project, and empty when all was given.
	KindMoveOutNext = "move.out.next"
	// KindMoveOutEnd has the computer let go of the project it gave: body is the project's id.
	KindMoveOutEnd = "move.out.end"
	// KindMoveOutAbort has it keep the project after all. Nothing answers differently when none was being given.
	KindMoveOutAbort = "move.out.abort"
)

// Pieces sends what is written to it on in pieces of HTTPPiece.
type Pieces struct {
	Send func([]byte) error
	buf  []byte
}

func (p *Pieces) Write(b []byte) (int, error) {
	p.buf = append(p.buf, b...)
	for len(p.buf) >= HTTPPiece {
		if err := p.Send(append([]byte(nil), p.buf[:HTTPPiece]...)); err != nil {
			return 0, err
		}
		p.buf = p.buf[HTTPPiece:]
	}
	return len(b), nil
}

// Flush sends what is left.
func (p *Pieces) Flush() error {
	if len(p.buf) == 0 {
		return nil
	}
	err := p.Send(p.buf)
	p.buf = nil
	return err
}
