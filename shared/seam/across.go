package seam

import "errors"

// A project's coordinator can message the coordinators of your other projects, wherever their records are. The
// control side knows where each project is and carries the message; these are the types both sides share.

// ProjectName is one of your projects as another project's coordinator sees it.
type ProjectName struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Repository is its owner/name, "" for a project without one.
	Repository string `json:"repository,omitempty"`
}

// ProjectMessage is a message from one project's coordinator to another's. The control side fills in FromName
// from what it knows of the project, not from what the sender says.
type ProjectMessage struct {
	From     string `json:"from"`
	FromName string `json:"from_name"`
	To       string `json:"to"`
	Text     string `json:"text"`
}

// ErrAway is a message not handed over because the computer that holds the other project is away: it was not
// delivered, so the sender may keep it and send it again later.
var ErrAway = errors.New("the other project's machine is away")
