package gateway

import (
	"context"

	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
)

// editorCredential fills an editor's credential request with what the broker knows of the session: its threads and
// the person who opened it, never what the computer says. False: no such session on that computer, so no credential.
func (s *Daemons) editorCredential(ctx context.Context, d *computers.Machine, g *pb.GitCredentialGet) bool {
	g.Threads, g.Person, g.Run, g.Project = nil, "", "", ""
	user, threads, ok := s.Editor.Opened(d.ID, g.EditorSession)
	if !ok || len(threads) == 0 {
		if s.host != nil {
			s.host.Audit(ctx, "machine:"+d.ID, "git.credential_refused", map[string]string{"editor": g.EditorSession, "repo": g.Path})
		}
		return false
	}
	g.Threads, g.Person = threads, user
	return true
}
