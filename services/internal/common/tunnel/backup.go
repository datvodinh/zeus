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
	// KindBackupInBegin opens a restore on the computer that will run the project: body is a BackupIn as JSON. The
	// sealed backup follows in backup.piece frames as the broker keeps it, and copy.commit ends it: the computer
	// then has the backup as a standby has its copy, and copy.take opens it.
	KindBackupInBegin = "backup.in.begin"
)

// BackupIn names the project to restore and carries the backup's data key, sealed for this computer's box key.
type BackupIn struct {
	Project string `json:"project"`
	Machine string `json:"machine"`
	Key     []byte `json:"key"`
}

// RestoreInfo is the info a backup's data key is sealed under for the computer that restores it.
func RestoreInfo(project, machine string) string {
	return "backup-restore-v1\n" + project + "\n" + machine
}

// BackupBegin names the project to back up and the key to seal it for (an X25519 public key).
type BackupBegin struct {
	Project string `json:"project"`
	Key     []byte `json:"key"`
}

// BackupInfo is the info a project's backup is sealed under: a backup opened as another project's does not open.
func BackupInfo(project string) string { return "project-backup-v1\n" + project }
