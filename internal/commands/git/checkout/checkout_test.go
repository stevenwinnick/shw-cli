package checkout

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"shw-cli/internal/testutil"
)

func TestDefaultSwitchesToDefaultBranch(t *testing.T) {
	localDir := cloneRepoWithDefaultBranch(t, "trunk")
	runGit(t, localDir, "switch", "-c", "feature")
	testutil.SetWorkingDir(t, localDir)

	if err := runDefault(nil); err != nil {
		t.Fatalf("runDefault returned error: %v", err)
	}

	if got := currentBranch(t, localDir); got != "trunk" {
		t.Fatalf("current branch got %q, want %q", got, "trunk")
	}
}

func TestDefaultFailsWhenRemoteHeadIsUnknown(t *testing.T) {
	localDir := cloneRepoWithDefaultBranch(t, "trunk")
	runGit(t, localDir, "switch", "-c", "feature")
	runGit(t, localDir, "remote", "set-head", "origin", "--delete")
	testutil.SetWorkingDir(t, localDir)

	err := runDefault(nil)
	if err == nil {
		t.Fatal("expected an error when origin/HEAD is not set")
	}
	if !strings.Contains(err.Error(), "git remote set-head origin --auto") {
		t.Fatalf("expected a hint for fixing origin/HEAD, got: %v", err)
	}
	if got := currentBranch(t, localDir); got != "feature" {
		t.Fatalf("current branch got %q, want %q", got, "feature")
	}
}

func TestDefaultRejectsExtraArgs(t *testing.T) {
	if err := runDefault([]string{"extra"}); err == nil {
		t.Fatal("expected an error for unexpected args")
	}
}

func TestCommandShape(t *testing.T) {
	cmd := Command()

	if cmd.Name != "checkout" {
		t.Fatalf("unexpected name: %q", cmd.Name)
	}
	if len(cmd.Children) != 1 || cmd.Children[0].Name != "default" {
		t.Fatalf("expected a single default subcommand, got %v", cmd.Children)
	}
	if cmd.Children[0].Run == nil {
		t.Fatal("expected default Run handler")
	}
}

func cloneRepoWithDefaultBranch(t *testing.T, branch string) string {
	t.Helper()

	rootDir := t.TempDir()
	remoteDir := filepath.Join(rootDir, "remote")
	localDir := filepath.Join(rootDir, "local")

	runGit(t, "", "init", "--initial-branch", branch, remoteDir)
	runGit(t, remoteDir, "config", "user.name", "Test User")
	runGit(t, remoteDir, "config", "user.email", "test@example.com")
	runGit(t, remoteDir, "commit", "--allow-empty", "-m", "initial")
	runGit(t, "", "clone", remoteDir, localDir)
	return localDir
}

func currentBranch(t *testing.T, dir string) string {
	t.Helper()

	return strings.TrimSpace(string(runGit(t, dir, "branch", "--show-current")))
}

func runGit(t *testing.T, dir string, args ...string) []byte {
	t.Helper()

	cmd := exec.Command("git", args...)
	if dir != "" {
		cmd.Dir = dir
	}
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, string(output))
	}

	return output
}
