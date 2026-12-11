package fleet

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"log/slog"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"google.golang.org/protobuf/proto"

	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// InstallConfig is where the daemon is downloaded from and where it connects, and how its release is checked.
type InstallConfig struct {
	PublicURL, DaemonURL, DownloadDir string
	// ReleaseKey checks release.json; without it no release is signed as far as this broker knows.
	ReleaseKey ed25519.PublicKey
	// Unsigned serves the binaries of a folder with no signed release, with the sha256 the broker computed (D4).
	Unsigned bool
}

// Installs serves the daemon install scripts and downloads, and offers the signed release to connected daemons.
type Installs struct {
	cfg    InstallConfig
	q      *store.Queries
	online *computers.Online
	logger *slog.Logger
	cache  releaseCache
	// offered is the signed manifest daemons were last offered (housekeeping goroutine only).
	offered string
}

func NewInstalls(cfg InstallConfig, q *store.Queries, online *computers.Online, logger *slog.Logger) *Installs {
	return &Installs{cfg: cfg, q: q, online: online, logger: logger}
}

var downloadName = regexp.MustCompile(`^daemon-[a-z]+-[a-z0-9]+(\.exe)?$`)

func (s *Installs) Script(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/x-shellscript")
	_, _ = w.Write([]byte(s.scriptFor(s.release(), false)))
}

func (s *Installs) PowerShell(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte(s.scriptFor(s.release(), true)))
}

// Download serves only what the checked release names: its binaries, and for a signed release the manifest and its
// signature as they were checked.
func (s *Installs) Download(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("file")
	c := s.release()
	w.Header().Set("Content-Type", "application/octet-stream")
	switch {
	case c.signed && name == "release.json":
		http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(c.manifest))
	case c.signed && name == "release.json.sig":
		http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(c.sig))
	case downloadName.MatchString(name) && c.files[name] != "":
		http.ServeFile(w, r, filepath.Join(s.cfg.DownloadDir, name))
	default:
		w.Header().Del("Content-Type")
		http.NotFound(w, r)
	}
}

// Refusal is why the pairing screen cannot hand out an install command, or "" when it can. A broker with no
// downloads folder makes setup codes for a daemon installed by hand, and its scripts refuse.
func (s *Installs) Refusal() string {
	if s.cfg.DownloadDir == "" || s.release().usable() {
		return ""
	}
	return NoSignedRelease + ": sign the daemon downloads, or start the broker with -unsigned-downloads"
}

// PairCommands are the one-liners for a setup code, keyed by OS.
func (s *Installs) PairCommands(code string) (unix, windows string) {
	pub := strings.TrimRight(s.cfg.PublicURL, "/")
	return "curl -fsSL " + pub + "/v1/install.sh | sh -s -- " + code,
		"$env:SETUP_CODE='" + code + "'; irm " + pub + "/v1/install.ps1 | iex"
}

// ServiceCommand runs the install script again for the service alone, on a computer that is paired.
func (s *Installs) ServiceCommand(osName string) string {
	pub := strings.TrimRight(s.cfg.PublicURL, "/")
	if osName == "windows" {
		return "$env:INSTALL_SERVICE_ONLY=1; irm " + pub + "/v1/install.ps1 | iex"
	}
	return "curl -fsSL " + pub + "/v1/install.sh | sh -s -- --service"
}

// Setup is a computer's Finish setup list as the apps get it: the daemon does not know this broker's public address,
// so the broker writes the service command in.
func (s *Installs) Setup(items []*pb.SetupItem, osName string) []*pb.SetupItem {
	out := make([]*pb.SetupItem, 0, len(items))
	for _, it := range items {
		if it.Key == "service" && it.Command == "" && s.cfg.PublicURL != "" {
			it = proto.CloneOf(it)
			it.Command = s.ServiceCommand(osName)
		}
		out = append(out, it)
	}
	return out
}

// OfferUpdate tells a daemon about the signed release when it runs another version; the daemon decides.
func (s *Installs) OfferUpdate(ctx context.Context, d *computers.Machine, running string) {
	c := s.release()
	if !c.signed || c.version == running {
		return
	}
	s.logger.Info("offering update", "machine", d.ID, "from", running, "to", c.version)
	_ = d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_DaemonUpdate{DaemonUpdate: &pb.DaemonUpdate{Manifest: c.manifest, Signature: c.sig}}})
}

// ReleaseTick offers a newly placed signed release to every connected daemon.
func (s *Installs) ReleaseTick(ctx context.Context) {
	c := s.release()
	if !c.signed || string(c.manifest) == s.offered {
		return
	}
	first := s.offered == ""
	s.offered = string(c.manifest)
	if first {
		return
	}
	for _, d := range s.online.All() {
		if m, err := s.q.GetMachine(ctx, d.ID); err == nil {
			s.OfferUpdate(ctx, d, m.Version)
		}
	}
}
