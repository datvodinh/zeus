package tunnel

// A project's backup (ADR 0007) is a snapshot as a standby's copy is, sealed on the computer that holds the project
// for the key your recovery phrase makes. The broker asks for it, carries the pieces and keeps them; it cannot open
// one.
const (
	// KindBackupOutBegin opens a snapshot of a project to give sealed: body is a BackupBegin as JSON. The answer is
	// the snapshot's mark. Its pieces are asked for with move.out.next and it ends with move.out.abort.
	KindBackupOutBegin = "backup.out.begin"
	// KindBackupPiece is the next piece of the sealed stream.
	KindBackupPiece = "backup.piece"
)

// BackupBegin names the project to back up and the key to seal it for (an X25519 public key).
type BackupBegin struct {
	Project string `json:"project"`
	Key     []byte `json:"key"`
}

// BackupInfo is the info a project's backup is sealed under: a backup opened as another project's does not open.
func BackupInfo(project string) string { return "project-backup-v1\n" + project }
