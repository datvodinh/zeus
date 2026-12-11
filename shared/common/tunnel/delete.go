package tunnel

// A deleted project leaves every computer: the one that holds it deletes its records, and each computer removes
// what it keeps of it outside them (pb.ProjectForget).
const (
	// KindProjectDelete has the computer that holds a project stop its work and delete its rows, blobs and the
	// copies it keeps of it: body is the project's id. A computer that does not hold it only drops its copies.
	KindProjectDelete = "project.delete"
)

// DeleteSchema is the records schema (migration 00049) that came with the daemon that knows KindProjectDelete: a
// computer on an older one cannot delete a project, so the broker refuses to delete one it holds.
const DeleteSchema = 49
