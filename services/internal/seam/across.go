package seam

// A project's coordinator can message the coordinators of your other projects, wherever their records are (ADR
// 0007). The control side knows where each project is and carries the message; these are the types both sides share.

// ProjectName is one of your projects as another project's coordinator sees it.
type ProjectName struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ProjectMessage is a message from one project's coordinator to another's. The control side fills in FromName
// from what it knows of the project, not from what the sender says.
type ProjectMessage struct {
	From     string `json:"from"`
	FromName string `json:"from_name"`
	To       string `json:"to"`
	Text     string `json:"text"`
}
