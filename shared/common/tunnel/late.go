package tunnel

import "encoding/json"

// The late records: what a computer whose standby took its project over wrote after the last copy. It set them aside
// when it came back (KindCopyAside); the broker carries a report of them to the computer that holds the project now,
// whose coordinator reviews them in a thread.
const (
	// KindLateList asks a computer which projects it keeps set aside: the answer is a JSON array of project ids.
	KindLateList = "late.list"
	// KindLateHeads asks the computer that holds a project where the copy it took from a computer ended: body is a
	// LateHeads as JSON, the answer the take's heads as JSON (late.Took), not_found when it took none.
	KindLateHeads = "late.heads"
	// KindLateOutBegin has the computer that set a project aside build the report of its late records: body is a
	// LateOut as JSON, the answer a LateSummary as JSON.
	KindLateOutBegin = "late.out.begin"
	// KindLateOutNext asks for the report's next piece: the answer is a HostFrame (move.blob or move.blob.end, its
	// stream the file's path in the report), empty at the end.
	KindLateOutNext = "late.out.next"
	// KindLateOutEnd has it delete the project's aside file: the report arrived, or there was none. KindLateOutAbort
	// drops the report it built and keeps the file. Body is the project's id.
	KindLateOutEnd   = "late.out.end"
	KindLateOutAbort = "late.out.abort"
	// KindLateBegin starts a report on the computer that holds the project: body is a LateBegin as JSON. The answer
	// is "have" when that report arrived before, and nothing is sent.
	KindLateBegin = "late.begin"
	// KindLatePiece is the next piece: body is the HostFrame the giving computer made.
	KindLatePiece = "late.piece"
	// KindLateCommit makes the report a thread for the coordinator, once: body is the project's id.
	KindLateCommit = "late.commit"
)

// LateSchema is the records schema (migration 00052, project_takes) that came with the daemon that knows the late.*
// frames: the broker sends them to no computer on an older one, and an aside file there waits until it updates.
const LateSchema = 52

// LateHeads names a take: the project and the computer it was taken from.
type LateHeads struct {
	Project string `json:"project"`
	From    string `json:"from"`
}

// LateOut asks for the report of a project set aside: FromName is the computer's own name, as the report says it.
type LateOut struct {
	Project  string          `json:"project"`
	FromName string          `json:"from_name"`
	Took     json.RawMessage `json:"took"`
}

// LateSummary says whether there is anything late: with Empty there is no report, and the aside file can go.
type LateSummary struct {
	Empty bool `json:"empty"`
	Files int  `json:"files"`
}

// LateBegin is a report on its way to the computer that holds the project: from the computer named, for the take
// at TakenMs.
type LateBegin struct {
	Project  string `json:"project"`
	From     string `json:"from"`
	FromName string `json:"from_name"`
	TakenMs  int64  `json:"taken_ms"`
}
