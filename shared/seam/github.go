package seam

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// GitHub is the forge's way to GitHub: the App's installation tokens, and a repository to read and change with one.
type GitHub interface {
	// App is where the GitHub App's remotes live and their host; ok is false when no App is set up.
	App() (web, host string, ok bool)
	// AppToken is an installation token for these repositories that writes: for calls made through the broker. A
	// computer's git gets ReadToken's.
	AppToken(ctx context.Context, repos []string) (value string, expires time.Time, err error)
	// ReadToken is an installation token that only reads these repositories.
	ReadToken(ctx context.Context, repos []string) (value string, expires time.Time, err error)
	// ChecksToken is an installation token that only reads these repositories' checks and commit statuses. GitHub
	// refuses it (GitHubError 422) while the app has no permission to read checks.
	ChecksToken(ctx context.Context, repos []string) (string, error)
	// On is the repository (owner/name), read and changed with token.
	On(repo, token string) Repo
	// Repositories are the repositories this workspace may name for a project, and the owners under which the App
	// may make one.
	Repositories(ctx context.Context) (repos []RepoInfo, owners []string, err error)
	// MakeRepository makes a private repository owner/name through the App; ErrRepositoryExists when the name is
	// taken on GitHub.
	MakeRepository(ctx context.Context, owner, name string) error
	// PushPermit lets machine push refs (branches, refs/heads/...) of repo through the broker's gate, PushGate: its
	// git reads with a token that cannot push.
	PushPermit(ctx context.Context, machine, repo string, refs []string) (string, error)
}

// PushGate is the host git pushes to instead of the git host: a computer's daemon takes these pushes to the broker,
// whose gate passes the branches a permit names. It is in .invalid, so nothing else ever answers to it.
const PushGate = "push.gate.invalid"

// RepoInfo is one repository the App reaches.
type RepoInfo struct {
	Name    string `json:"name"`
	Private bool   `json:"private"`
}

// ErrRepositoryExists is GitHub refusing to make a repository whose name is taken.
var ErrRepositoryExists = errors.New("a repository with that name exists on GitHub")

// Repo reads and changes one repository.
type Repo interface {
	// Open opens a pull request.
	Open(ctx context.Context, p NewPull) (Opened, error)
	// Pull reads one pull request.
	Pull(ctx context.Context, n int) (*Pull, error)
	// Files is a page (from 1) of what a pull request changes, FilesPage files at most.
	Files(ctx context.Context, n, page int) ([]File, error)
	// Checks lists the check runs and commit statuses on a commit, as passed, failed, running or skipped.
	Checks(ctx context.Context, sha string) ([]Check, error)
	// Merge merges a pull request whose head is still sha, with the first way the repository allows: a merge commit,
	// a squash, a rebase.
	Merge(ctx context.Context, n int, sha string) error
	// CanPush is whether the token may push to the repository.
	CanPush(ctx context.Context) (bool, error)
	// DefaultBranch is the repository's default branch.
	DefaultBranch(ctx context.Context) (string, error)
	// Branch makes branch from the head of the default branch, unless it is there already.
	Branch(ctx context.Context, branch string) error
	// Ahead is how many commits head has that base does not.
	Ahead(ctx context.Context, base, head string) (int, error)
	// OpenPull is the number of the open pull request from head into base, or 0 when there is none.
	OpenPull(ctx context.Context, head, base string) (int, error)
	// ReadFile is a file as branch has it; found is false when it has no such file.
	ReadFile(ctx context.Context, branch, path string) (body []byte, found bool, err error)
	// Commit puts changes on branch as one commit on its head and answers the commit. ErrMoved when the branch
	// moved meanwhile; ErrStale when a change's file is no longer its base.
	Commit(ctx context.Context, branch, message string, changes []FileChange) (string, error)
	// Blob is the bytes git keeps under a blob's name.
	Blob(ctx context.Context, sha string) ([]byte, error)
	// ListFiles is every file under prefix on branch, path to git blob SHA.
	ListFiles(ctx context.Context, branch, prefix string) (map[string]string, error)
	// BranchFrom makes branch at the head of from, unless it is there already.
	BranchFrom(ctx context.Context, branch, from string) error
	// Close closes a pull request without merging it.
	Close(ctx context.Context, n int) error
}

// FileChange is one file of a commit: its new body, or its removal.
type FileChange struct {
	Path   string `json:"path"`
	Body   []byte `json:"body,omitempty"`
	Delete bool   `json:"delete,omitempty"`
	// Base is the blob the change was made from, NoFile when there was none: the commit is refused when the branch
	// has anything else at Path. Empty checks nothing.
	Base string `json:"base,omitempty"`
}

// NoFile is the base of a change made where the branch had no file: git's name for no object.
const NoFile = "0000000000000000000000000000000000000000"

// ErrMoved is a commit refused because its branch moved on since its head was read.
var ErrMoved = errors.New("the branch moved")

// ErrStale is a commit refused because a file it changes is no longer the version the change was made from.
var ErrStale = errors.New("a file changed since the change was made from it")

// GitHubError is a GitHub API refusal.
type GitHubError struct {
	Status  int
	Message string
}

func (e *GitHubError) Error() string { return fmt.Sprintf("GitHub: %s (%d)", e.Message, e.Status) }

// NewPull is a pull request to open. An empty Base means the repository's default branch.
type NewPull struct {
	Head, Base, Title, Body string
	Draft                   bool
}

// Opened is an open pull request.
type Opened struct {
	Number int    `json:"number"`
	URL    string `json:"html_url"`
}

// Pull is a pull request as GitHub has it now.
type Pull struct {
	Number       int    `json:"number"`
	Title        string `json:"title"`
	URL          string `json:"html_url"`
	State        string `json:"state"`
	Draft        bool   `json:"draft"`
	Merged       bool   `json:"merged"`
	Additions    int32  `json:"additions"`
	Deletions    int32  `json:"deletions"`
	ChangedFiles int32  `json:"changed_files"`
	Head         Branch `json:"head"`
	Base         Branch `json:"base"`
}

// Branch is one side of a pull request.
type Branch struct {
	Ref string `json:"ref"`
	SHA string `json:"sha"`
}

// Lifecycle is open, draft, merged or closed.
func (p *Pull) Lifecycle() string {
	switch {
	case p.Merged:
		return "merged"
	case p.State == "closed":
		return "closed"
	case p.Draft:
		return "draft"
	default:
		return "open"
	}
}

// File is one file of a pull request. GitHub leaves the patch out for a binary file and for one that is too large.
type File struct {
	Path      string `json:"filename"`
	OldPath   string `json:"previous_filename"`
	Status    string `json:"status"`
	Additions int32  `json:"additions"`
	Deletions int32  `json:"deletions"`
	Changes   int32  `json:"changes"`
	Patch     string `json:"patch"`
}

// FilesPage is how many files a page of Files holds.
const FilesPage = 50

// Check is one check run or commit status on a commit.
type Check struct {
	Name, State, Detail, URL string
}
