package workplace

import (
	"strings"
	"testing"
)

func TestTheBriefNamesOnlyStepsThatStillConfirm(t *testing.T) {
	t.Parallel()
	if strings.Contains(workerBrief, "production") {
		t.Error("the brief says changing production confirms; production deploys left the short list in v1.56")
	}
	for _, step := range []string{"publishing a package", "pushing to a default branch", "capability"} {
		if !strings.Contains(workerBrief, step) {
			t.Errorf("the brief does not name %q among the steps that confirm", step)
		}
	}
	if !strings.Contains(workerBrief, "push that branch (git push origin HEAD), as a push to any other branch is refused") {
		t.Error("the brief does not say the broker's gate takes only the thread's branch")
	}
}

func TestTheBriefPutsDocumentsInTheRepository(t *testing.T) {
	t.Parallel()
	for _, want := range []string{".zeus/files/", "file_propose", "leave .zeus/ out", "open_pull_request", "Redact secrets", "5 MB"} {
		if !strings.Contains(workerBrief, want) {
			t.Errorf("the brief does not say %q", want)
		}
	}
}

func TestTheBriefSaysWhatToDoAboutAnotherRepository(t *testing.T) {
	t.Parallel()
	for _, want := range []string{"A project has one repository", "the project memory lists as ones this project may also read", "a submodule's too", "message_coordinator which repository"} {
		if !strings.Contains(workerBrief, want) {
			t.Errorf("the brief does not say %q", want)
		}
	}
}
