package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func envFile(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "broker.env")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLoadEnvFileSetsWhatTheEnvironmentLeavesUnsetOrEmpty(t *testing.T) {
	t.Setenv("ENVFILE_T_SET", "from the environment")
	t.Setenv("ENVFILE_T_EMPTY", "")
	t.Setenv("ENVFILE_T_NEW", "")
	t.Setenv("ENVFILE_T_SPACED", "")
	t.Setenv("ENVFILE_T_QUOTED", "")
	t.Setenv("ENVFILE_T_BLANK", "")
	p := envFile(t, strings.Join([]string{
		"# a comment",
		"",
		"ENVFILE_T_SET=from the file",
		"ENVFILE_T_EMPTY=filled",
		"ENVFILE_T_NEW=a=b=c",
		"  ENVFILE_T_SPACED = kept as it is ",
		`ENVFILE_T_QUOTED="not unquoted"`,
		"   # indented comment",
		"ENVFILE_T_BLANK=",
	}, "\n"))

	if err := loadEnvFile(p); err != nil {
		t.Fatalf("loadEnvFile: %v", err)
	}
	for k, want := range map[string]string{
		"ENVFILE_T_SET":    "from the environment",
		"ENVFILE_T_EMPTY":  "filled",
		"ENVFILE_T_NEW":    "a=b=c",
		"ENVFILE_T_SPACED": " kept as it is",
		"ENVFILE_T_QUOTED": `"not unquoted"`,
		"ENVFILE_T_BLANK":  "",
	} {
		if got := os.Getenv(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
}

func TestLoadEnvFileFailsForAFileThatIsNotThere(t *testing.T) {
	t.Parallel()
	err := loadEnvFile(filepath.Join(t.TempDir(), "missing.env"))
	if err == nil || !strings.HasPrefix(err.Error(), "env file: ") {
		t.Fatalf("error = %v, want one that names the env file", err)
	}
}

func TestLoadEnvFileNamesTheBadLineByNumberAndNeverQuotesIt(t *testing.T) {
	for name, c := range map[string]struct {
		body string
		line string
	}{
		"no equals sign": {"ENVFILE_T_OK=1\n# note\nhunter2-is-the-secret\n", "line 3"},
		"no key":         {"=hunter2-is-the-secret\n", "line 1"},
		"a blank key":    {"\n   =hunter2-is-the-secret\n", "line 2"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("ENVFILE_T_OK", "")
			err := loadEnvFile(envFile(t, c.body))
			if err == nil {
				t.Fatal("a line that is not KEY=VALUE was accepted")
			}
			if !strings.Contains(err.Error(), c.line+" is not KEY=VALUE") {
				t.Fatalf("error = %v, want it to name %s", err, c.line)
			}
			if strings.Contains(err.Error(), "hunter2") {
				t.Fatalf("the error quotes the line, which may hold a secret: %v", err)
			}
		})
	}
}
