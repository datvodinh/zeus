package fleet

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"log/slog"
	"maps"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"google.golang.org/protobuf/proto"

	"example.com/app/shared/common"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// InstallConfig is where the daemon is downloaded from and where it connects, and how its release is checked.
type InstallConfig struct {
	PublicURL, DaemonURL, DownloadDir string
	// FetchedDir is where Fetch puts the release of the broker's own version; empty when it fetches none.
	FetchedDir string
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
	// ticked is the signed manifest of the last ReleaseTick (housekeeping goroutine only), and offers when each
	// computer was last offered one.
	ticked string
	mu     sync.Mutex
	offers map[string]time.Time
	// Changed sends a computer's row to the apps.
	Changed func(ctx context.Context, machines ...string)
	// Freed is called when a computer that was held back no longer is, for the threads that wait for one.
	Freed func(ctx context.Context)
}

// offerAgain is how long a computer that is held back has to take a release before it is offered it once more: its
// download may have failed, and it asks for none by itself.
const offerAgain = 5 * time.Minute

func NewInstalls(cfg InstallConfig, q *store.Queries, online *computers.Online, logger *slog.Logger) *Installs {
	return &Installs{cfg: cfg, q: q, online: online, logger: logger, offers: map[string]time.Time{}}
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
		http.ServeFile(w, r, filepath.Join(c.dir, name))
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

// updateItem is the line of a computer that gets no new agents until it has the release.
func (s *Installs) updateItem(to, osName string) *pb.SetupItem {
	it := &pb.SetupItem{Key: "update", Title: "It needs version " + to, Text: "It updates itself, and gets no new agents until then."}
	if s.cfg.PublicURL != "" {
		it.Text += " If it stays like this, run this once on this machine:"
		it.Command = s.ServiceCommand(osName)
	}
	return it
}

// Behind is the signed release that a computer's daemon is too old for, or "". One that is newer than the release is not
// held back, since it takes no older one, nor is one of a system that the release has no daemon for.
func (s *Installs) Behind(running, osName, arch string) string {
	c := s.release()
	if c.signed && c.files[downloadFor(osName, arch)] != "" && common.NewerVersion(c.version, running) {
		return c.version
	}
	return ""
}

// downloadFor is the name of the binary of a computer, whose daemon calls darwin macos.
func downloadFor(osName, arch string) string {
	switch osName {
	case "macos":
		return "daemon-darwin-" + arch
	case "windows":
		return "daemon-windows-" + arch + ".exe"
	}
	return "daemon-" + osName + "-" + arch
}

// OfferUpdate tells a daemon about the signed release when it runs another version; the daemon decides.
func (s *Installs) OfferUpdate(ctx context.Context, d *computers.Machine, running string) {
	c := s.release()
	if !c.signed || c.version == running {
		return
	}
	s.mu.Lock()
	s.offers[d.ID] = time.Now()
	s.mu.Unlock()
	s.logger.Info("offering update", "machine", d.ID, "from", running, "to", c.version)
	_ = d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_DaemonUpdate{DaemonUpdate: &pb.DaemonUpdate{Manifest: c.manifest, Signature: c.sig}}})
}

// ReleaseTick tells every connected daemon of a signed release that is new here, holds back the older ones, and offers
// it again to one that stays behind. It looks at each computer every time: one may connect while a release comes.
func (s *Installs) ReleaseTick(ctx context.Context) {
	manifest := string(s.release().manifest)
	fresh := manifest != s.ticked
	s.ticked = manifest
	freed, online := false, map[string]bool{}
	for _, d := range s.online.All() {
		online[d.ID] = true
		m, err := s.q.GetMachine(ctx, d.ID)
		if err != nil {
			continue
		}
		to := s.Behind(m.Version, m.Os, m.Arch)
		freed = s.mark(ctx, &m, to) && to == "" || freed
		if fresh || to != "" && s.offeredBefore(d.ID, time.Now().Add(-offerAgain)) {
			s.OfferUpdate(ctx, d, m.Version)
		}
	}
	s.mu.Lock()
	maps.DeleteFunc(s.offers, func(id string, _ time.Time) bool { return !online[id] })
	s.mu.Unlock()
	if freed && s.Freed != nil {
		s.Freed(ctx)
	}
}

func (s *Installs) offeredBefore(machine string, t time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.offers[machine].Before(t)
}

// mark writes down which release a computer is too old for, for the project side to place no agent there, and says
// whether that changed. A computer that said hello on another version meanwhile keeps what its hello wrote.
func (s *Installs) mark(ctx context.Context, m *store.Machine, to string) bool {
	if computers.FactsOf(*m).UpdateTo == to {
		return false
	}
	n, err := s.q.SetMachineUpdateTo(ctx, store.SetMachineUpdateToParams{ID: m.ID, Version: m.Version, UpdateTo: to})
	if err != nil {
		s.logger.Error("a computer's update is not written down", "machine", m.ID, "err", err)
	}
	if err != nil || n == 0 {
		return false
	}
	if s.Changed != nil {
		s.Changed(ctx, m.ID)
	}
	return true
}
